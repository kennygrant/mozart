// mozart plays Mozart's Twelve Variations on "Ah, vous dirai-je, Maman", K. 265,
// from the settings files in this repository. It is a Go version of the playing
// scripts in scripts/k265; the Python scripts are unchanged and still make the scores.
//
// It needs two other programs, FluidSynth and ffmpeg (brew install fluidsynth ffmpeg),
// and the piano sound, which "mozart soundfont" fetches.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const usage = `mozart plays Mozart's Twelve Variations, K. 265, from this repository's settings files.

  mozart list                     the pieces
  mozart play thema               play a piece as published: writes an MP3 and its MIDI
  mozart play var5 --tempo 0.9    ... a tenth slower
  mozart play all                 every piece
  mozart render file.mid          turn any MIDI file into an MP3 with the same piano and hall
  mozart soundfont                fetch the piano sound (32 MB, once)

Options for play:
  --tempo 0.9        slower (below 1) or faster (above 1)
  --lh -5            the left hand softer (-) or louder (+); 3.5 is about 1 dB
  --rh 4             the right hand softer or louder
  --hall concert     the room: hall, concert, concert_big or concert_wet
  --seed 3           different small random variations
  --settings FILE    play from this settings file instead of the published one
  --midi             write only the MIDI file (FluidSynth and ffmpeg are not needed)
Options for play and render:
  --out FILE         the MP3 to write (default: music/k265/out/<name>.mp3)
  --overwrite        replace files that exist (without it, mozart stops)

A piece is thema, var1 ... var12. Beside each MP3, play writes the MIDI and the
settings it used; copy that settings file, edit it, and play it with --settings.
Run mozart from anywhere inside the repository.
`

const (
	soundFontURL = "https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/main/GeneralUser-GS.sf2"
	soundFontSum = "9575028c7a1f589f5770fccc8cff2734566af40cd26ed836944e9a5152688cfe" // version 2.0.3
)

func main() {
	if err := runCommand(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "mozart:", err)
		os.Exit(1)
	}
}

// options are the command's words: plain ones, and --name value pairs.
type options struct {
	words []string
	named map[string]string
}

var flagsWithoutValue = map[string]bool{"midi": true, "overwrite": true, "plain": true, "help": true}

func readOptions(args []string) (options, error) {
	o := options{named: map[string]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" || isNumber(a) {
			o.words = append(o.words, a)
			continue
		}
		name := strings.TrimLeft(a, "-")
		if key, value, found := strings.Cut(name, "="); found { // --tempo=0.9
			o.named[key] = value
			continue
		}
		if flagsWithoutValue[name] {
			o.named[name] = "yes"
			continue
		}
		if i+1 >= len(args) {
			return o, fmt.Errorf("--%s needs a value", name)
		}
		i++
		o.named[name] = args[i]
	}
	return o, nil
}

func isNumber(s string) bool { _, err := strconv.ParseFloat(s, 64); return err == nil }

func (o options) number(name string) (float64, bool, error) {
	text, ok := o.named[name]
	if !ok {
		return 0, false, nil
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, false, fmt.Errorf("--%s %s: not a number", name, text)
	}
	return v, true, nil
}

func runCommand(args []string) error {
	o, err := readOptions(args)
	if err != nil {
		return err
	}
	if len(o.words) == 0 || o.named["help"] != "" || o.words[0] == "help" {
		fmt.Print(usage)
		return nil
	}
	for name := range o.named {
		switch name {
		case "tempo", "lh", "rh", "hall", "seed", "settings", "midi", "out", "overwrite", "plain", "help":
		default:
			return fmt.Errorf("unknown option --%s (run mozart with no words to see the options)", name)
		}
	}
	switch o.words[0] {
	case "list":
		return list()
	case "soundfont":
		root, err := repoRoot()
		if err != nil {
			return err
		}
		return fetchSoundFont(root)
	case "play":
		if len(o.words) < 2 {
			return errors.New("which piece? For example: mozart play thema")
		}
		names := o.words[1:]
		if len(names) == 1 && names[0] == "all" {
			names = pieceOrder
		}
		if len(names) > 1 && (o.named["out"] != "" || o.named["settings"] != "") {
			return errors.New("--out and --settings are for one piece at a time")
		}
		for _, name := range names {
			if err := play(name, o); err != nil {
				return err
			}
		}
		return nil
	case "render":
		if len(o.words) != 2 {
			return errors.New("which MIDI file? For example: mozart render music/k265/midi/k265_thema.mid")
		}
		return render(o.words[1], o)
	}
	return fmt.Errorf("unknown command %q (run mozart with no words to see the commands)", o.words[0])
}

// repoRoot finds the top of the repository: the folder that holds music/k265,
// looking upwards from where mozart is run, then from where the program itself is.
func repoRoot() (string, error) {
	starts := []string{}
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	for _, dir := range starts {
		for {
			if info, err := os.Stat(filepath.Join(dir, "music", "k265", "midi", "settings")); err == nil && info.IsDir() {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", errors.New("can't find the repository (the folder with music/k265 in it); run mozart from inside it")
}

func list() error {
	pieces, err := loadPieces()
	if err != nil {
		return err
	}
	for _, name := range pieceOrder {
		p := pieces[name]
		order, _ := playingOrder(p.Bars, nil)
		fmt.Printf("  %-6s  %-14s  %s time, %d bars written, %d played\n", name, p.Title, p.Time, len(p.Bars), len(order))
	}
	return nil
}

func soundFontPath(root string) string {
	return filepath.Join(root, "soundfonts", "GeneralUser-GS.sf2")
}

func fetchSoundFont(root string) error {
	path := soundFontPath(root)
	if sum, err := fileSum(path); err == nil && sum == soundFontSum {
		fmt.Println(path, "is already here and correct.")
		return nil
	} else if err == nil {
		return fmt.Errorf("%s exists but is not GeneralUser GS 2.0.3; move it away and run this again", path)
	}
	fmt.Println("Fetching the piano sound, GeneralUser GS by S. Christian Collins (32 MB) ...")
	resp, err := http.Get(soundFontURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("fetching %s: %s", soundFontURL, resp.Status)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	part := path + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(part, path); err != nil {
		return err
	}
	if sum, _ := fileSum(path); sum != soundFontSum {
		fmt.Println("Note: this is not version 2.0.3 (the author may have published a newer one).")
		fmt.Println("It will probably work, but the sound may differ a little from the published files.")
	}
	fmt.Println("Saved", path)
	return nil
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// needTools checks that the piano and the two programs are there, and says what to do if not.
func needTools(root string) error {
	for _, tool := range []string{"fluidsynth", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s is not installed (on a Mac: brew install fluidsynth ffmpeg)", tool)
		}
	}
	if _, err := os.Stat(soundFontPath(root)); err != nil {
		return errors.New("the piano sound is not here yet; run: mozart soundfont")
	}
	return nil
}

// free stops if a file exists, unless --overwrite was given.
func free(o options, paths ...string) error {
	if o.named["overwrite"] != "" {
		return nil
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("%s exists; choose another --out, or add --overwrite", p)
		}
	}
	return nil
}

func play(name string, o options) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	pieces, err := loadPieces()
	if err != nil {
		return err
	}
	settingsPath := o.named["settings"]
	if settingsPath == "" {
		if pieces[name] == nil {
			return fmt.Errorf("there is no piece called %q (they are thema, var1 ... var12)", name)
		}
		settingsPath = filepath.Join(root, "music", "k265", "midi", "settings", "k265_"+name+".json")
	}
	_, raw, err := loadSettings(settingsPath)
	if err != nil {
		return fmt.Errorf("reading the settings: %w", err)
	}

	// The changes asked for on the command line are made to the settings, so the
	// settings file written beside the MP3 says exactly what was played.
	var changes []string
	style, _ := raw["style"].(map[string]any)
	if style == nil {
		return fmt.Errorf("%s has no \"style\" part", settingsPath)
	}
	if tempo, ok, err := o.number("tempo"); err != nil {
		return err
	} else if ok {
		if tempo <= 0 {
			return errors.New("--tempo must be above 0")
		}
		times, _ := raw["beat_times"].([]any)
		for i, t := range times {
			if v, ok := t.(float64); ok {
				times[i] = v / tempo
			}
		}
		if bpm, ok := raw["tempo_bpm"].(float64); ok {
			raw["tempo_bpm"] = bpm * tempo
		}
		changes = append(changes, fmt.Sprintf("tempo x %g", tempo))
	}
	if lh, ok, err := o.number("lh"); err != nil {
		return err
	} else if ok {
		was, _ := style["lh_vel"].(float64)
		style["lh_vel"] = was + lh
		changes = append(changes, fmt.Sprintf("left hand %+g", lh))
	}
	if seed, ok, err := o.number("seed"); err != nil {
		return err
	} else if ok {
		style["seed"] = seed
		changes = append(changes, fmt.Sprintf("seed %g", seed))
	}
	if hall := o.named["hall"]; hall != "" {
		if _, ok := halls[hall]; !ok {
			return fmt.Errorf("unknown reverb %q (there are: hall, concert, concert_big, concert_wet)", hall)
		}
		raw["reverb"] = hall
		changes = append(changes, "reverb "+hall)
	}
	s, err := settingsFrom(raw)
	if err != nil {
		return fmt.Errorf("reading the settings: %w", err)
	}
	piece := pieces[s.Piece]
	if piece == nil {
		return fmt.Errorf("%s is for a piece called %q, which is not in the notes", settingsPath, s.Piece)
	}
	if rh, ok, err := o.number("rh"); err != nil {
		return err
	} else if ok { // every played bar of the right hand
		order, _ := playingOrder(piece.Bars, s.PlayRepeats)
		bars := make([]any, len(order))
		for i := range bars {
			was := 0.0
			if i < len(s.RHBarVel) {
				was = s.RHBarVel[i]
			}
			bars[i] = was + rh
		}
		raw["rh_bar_vel"] = bars
		changes = append(changes, fmt.Sprintf("right hand %+g", rh))
		if s, err = settingsFrom(raw); err != nil {
			return err
		}
	}

	out := o.named["out"]
	if out == "" {
		out = filepath.Join(root, "music", "k265", "out", piece.Name+".mp3")
	}
	if !strings.HasSuffix(strings.ToLower(out), ".mp3") {
		return fmt.Errorf("%s: the audio is written as MP3; use a name ending .mp3", out)
	}
	base := strings.TrimSuffix(out, filepath.Ext(out))
	midi, saved := base+".mid", base+".json"
	midiOnly := o.named["midi"] != ""
	if midiOnly {
		err = free(o, midi, saved)
	} else {
		if err = needTools(root); err == nil {
			err = free(o, out, midi, saved)
		}
	}
	if err != nil {
		return err
	}

	events, err := perform(piece, s, o.named["plain"] != "")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := writeMIDI(midi, events); err != nil {
		return err
	}
	raw["mp3"], raw["midi"] = filepath.Base(out), filepath.Base(midi)
	raw["played_by"] = "mozart (the Go program)"
	if len(changes) > 0 {
		raw["changes"] = strings.Join(changes, ", ")
	}
	if text, err := json.MarshalIndent(raw, "", " "); err == nil {
		if err := os.WriteFile(saved, append(text, '\n'), 0o644); err != nil {
			return err
		}
	}
	length := events[len(events)-1].Time
	what := piece.Title
	if len(changes) > 0 {
		what += " (" + strings.Join(changes, ", ") + ")"
	}
	if midiOnly {
		fmt.Printf("%s: %.0f s  ->  %s\n", what, length, midi)
		return nil
	}
	hall := s.Reverb
	if hall == "" {
		hall = "hall" // settings from before the reverb was recorded
	}
	peak := -1.0
	if s.PeakDB != nil {
		peak = *s.PeakDB
	}
	if err := renderAudio(midi, out, soundFontPath(root), hall, peak); err != nil {
		return err
	}
	fmt.Printf("%s: %.0f s  ->  %s  (+ .mid and .json beside it)\n", what, length, out)
	return nil
}

func render(midi string, o options) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	if _, err := os.Stat(midi); err != nil {
		return err
	}
	out := o.named["out"]
	if out == "" {
		name := strings.TrimSuffix(filepath.Base(midi), filepath.Ext(midi))
		out = filepath.Join(root, "music", "k265", "out", name+".mp3")
	}
	if !strings.HasSuffix(strings.ToLower(out), ".mp3") {
		return fmt.Errorf("%s: the audio is written as MP3; use a name ending .mp3", out)
	}
	hall := o.named["hall"]
	if hall == "" {
		hall = defaultHall
	}
	if err := needTools(root); err != nil {
		return err
	}
	if err := free(o, out); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := renderAudio(midi, out, soundFontPath(root), hall, -1); err != nil {
		return err
	}
	fmt.Printf("%s  ->  %s  (reverb: %s)\n", midi, out, hall)
	return nil
}
