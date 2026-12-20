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
	"slices"
	"strconv"
	"strings"
)

const usage = `mozart plays piano music from a MusicXML file, shaped by a settings file.

  mozart play piece.musicxml      play the notes in a MusicXML file: writes an MP3 and its MIDI.
                                  If piece.json is beside it, that settings file shapes the playing;
                                  if not, it is played plainly
  mozart play piece.musicxml --settings other.json
  mozart play thema               one of this repository's pieces (Mozart, K. 265), with its settings
  mozart play var5 --tempo 0.9    ... a tenth slower
  mozart play all                 all thirteen
  mozart list                     this repository's pieces
  mozart render file.mid          turn any MIDI file into an MP3 with the same piano and hall
  mozart soundfont                fetch the piano sound (32 MB, once)

Options for play:
  --tempo 0.9        slower (below 1) or faster (above 1)
  --lh -5            the left hand softer (-) or louder (+); 3.5 is about 1 dB
  --rh 4             the right hand softer or louder
  --hall concert     the room: hall, concert, concert_big or concert_wet
  --seed 3           different small random variations
  --settings FILE    the piece's settings file: the choices made for this piece
  --player FILE      a player file: the general way of playing, for any piece
  --midi             write only the MIDI file (FluidSynth and ffmpeg are not needed)
Options for play and render:
  --out FILE         the MP3 to write (default: music/k265/out/<name>.mp3)
  --overwrite        replace files that exist (without it, mozart stops)

This repository's pieces are thema, var1 ... var12. Beside each MP3, play writes the MIDI
and the settings it used (name.played.json); copy that file, edit it, and play it with
--settings, or save it as piece.json beside piece.musicxml.
Inside the mozart repository the files go to music/k265/out/; elsewhere, to the folder
you are in.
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

func toAny(list []float64) []any {
	out := make([]any, len(list))
	for i, v := range list {
		out[i] = v
	}
	return out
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
		case "tempo", "lh", "rh", "hall", "seed", "settings", "player", "midi", "out", "overwrite", "plain", "help":
		default:
			return fmt.Errorf("unknown option --%s (run mozart with no words to see the options)", name)
		}
	}
	switch o.words[0] {
	case "list":
		return list()
	case "soundfont":
		return fetchSoundFont()
	case "play":
		if len(o.words) < 2 {
			return errors.New("which piece? For example: mozart play thema")
		}
		names := o.words[1:]
		if len(names) == 1 && names[0] == "all" {
			names = k265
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
func repoRoot() (string, error) { return repoRootFrom(true) }

func repoRootFrom(programToo bool) (string, error) {
	starts := []string{}
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil && programToo {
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

// k265 names the pieces of Mozart's K. 265 kept in this repository, in order. Each
// can be played by its short name: "thema" stands for music/k265/xml/k265_thema.musicxml
// with the settings music/k265/midi/settings/k265_thema.json.
var k265 = []string{"thema", "var1", "var2", "var3", "var4", "var5", "var6", "var7", "var8", "var9", "var10", "var11", "var12"}

// k265Files gives the score and settings files of one of those pieces.
func k265Files(name string) (score, settings string, err error) {
	if !slices.Contains(k265, name) {
		return "", "", fmt.Errorf("%q is not a MusicXML file (its name should end .musicxml, .xml or .mxl), nor one of this repository's pieces (thema, var1 ... var12)", name)
	}
	root, err := repoRoot()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(root, "music", "k265")
	return filepath.Join(dir, "xml", "k265_"+name+".musicxml"), filepath.Join(dir, "midi", "settings", "k265_"+name+".json"), nil
}

func list() error {
	for _, name := range k265 {
		score, _, err := k265Files(name)
		if err != nil {
			return err
		}
		p, err := readMusicXML(score)
		if err != nil {
			return err
		}
		order, _ := playingOrder(p.score, nil)
		fmt.Printf("  %-6s  %-24s  %s time, %d bars written, %d played\n", name, p.Title, p.Time, len(p.score), len(order))
	}
	return nil
}

// soundFontPath is where the piano sound is kept: in the repository's soundfonts
// folder when mozart is run inside the repository, else in a folder of the user's own.
func soundFontPath() string {
	const name = "GeneralUser-GS.sf2"
	if root, err := repoRoot(); err == nil {
		return filepath.Join(root, "soundfonts", name)
	}
	if dir, err := os.UserCacheDir(); err == nil {
		return filepath.Join(dir, "mozart", name)
	}
	return name
}

// outFolder is where files are written when --out is not given.
func outFolder() string {
	if root, err := repoRootFrom(false); err == nil { // only when run from inside the repository
		return filepath.Join(root, "music", "k265", "out")
	}
	return "."
}

func fetchSoundFont() error {
	path := soundFontPath()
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
func needTools() error {
	for _, tool := range []string{"fluidsynth", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s is not installed (on a Mac: brew install fluidsynth ffmpeg)", tool)
		}
	}
	if _, err := os.Stat(soundFontPath()); err != nil {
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

// isScoreFile says whether a word names a MusicXML file and not a built-in piece.
func isScoreFile(word string) bool {
	lower := strings.ToLower(word)
	return strings.HasSuffix(lower, ".musicxml") || strings.HasSuffix(lower, ".xml") || strings.HasSuffix(lower, ".mxl")
}

// plainSettings is how a piece is played when no settings file is given: a steady
// tempo with a little give at the phrase ends, repeats a little softer, all trills.
func plainSettings() map[string]any {
	return map[string]any{
		"style": map[string]any{"trills": "all", "seed": 7.0, "lh_vel": 0.0, "timing": false, "loudness": false},
	}
}

// loadPlayer reads a player file: the "style" part of a settings file on its own
// (scripts/k265/ligoratti_lessons.json is one), or a whole settings file, of which
// the style part is taken. Keys beginning with "_" are notes for the reader.
func loadPlayer(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	player := map[string]any{}
	if err := json.Unmarshal(data, &player); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if style, ok := player["style"].(map[string]any); ok {
		player = style
	}
	for key := range player {
		if strings.HasPrefix(key, "_") {
			delete(player, key)
		}
	}
	return player, nil
}

func play(name string, o options) error {
	settingsPath := o.named["settings"]
	score := name
	if isScoreFile(name) {
		beside := strings.TrimSuffix(name, filepath.Ext(name)) + ".json"
		if _, err := os.Stat(beside); settingsPath == "" && err == nil {
			settingsPath = beside
		}
	} else { // one of this repository's pieces, by its short name
		var own string
		var err error
		if score, own, err = k265Files(name); err != nil {
			return err
		}
		if settingsPath == "" {
			settingsPath = own
		}
	}
	piece, err := readMusicXML(score)
	if err != nil {
		return err
	}
	raw := plainSettings()
	if settingsPath != "" {
		var err error
		if _, raw, err = loadSettings(settingsPath); err != nil {
			return fmt.Errorf("reading the settings: %w", err)
		}
	}

	// The style is built up in layers: the plain defaults, then the player file,
	// then the piece's own settings, which have the last word.
	var changes []string
	style := plainSettings()["style"].(map[string]any)
	if path := o.named["player"]; path != "" {
		player, err := loadPlayer(path)
		if err != nil {
			return fmt.Errorf("reading the player: %w", err)
		}
		for key, v := range player {
			style[key] = v
		}
		changes = append(changes, "player "+filepath.Base(path))
	}
	if own, ok := raw["style"].(map[string]any); ok {
		for key, v := range own {
			style[key] = v
		}
	}
	raw["style"] = style

	// A shape changes the player's rules for this piece (rules_override), and is
	// turned into bar-by-bar values, unless the settings already hold those.
	shape, err := readShape(raw)
	if err != nil {
		return err
	}
	if shape != nil {
		for key, v := range shape.RulesOverride {
			style[key] = v
		}
	}

	// The player's rules become the moment of every beat and the loudness of every
	// bar, unless the piece's settings already give them.
	if s, err := settingsFrom(raw); err != nil {
		return fmt.Errorf("reading the settings: %w", err)
	} else if rules := s.Style; s.BeatTimes == nil && rules.usesRules() || s.BarVel == nil && (rules.BarVel != nil || rules.BarVelInPhrase != nil) {
		times, vel, bpm, err := plan(piece, s)
		if err != nil {
			return err
		}
		if s.BeatTimes == nil && rules.usesRules() {
			raw["beat_times"], raw["tempo_bpm"] = toAny(times), bpm
			style["timing"] = true
		}
		if s.BarVel == nil {
			raw["bar_vel"] = toAny(vel)
			style["loudness"] = true
		}
	}

	if _, given := raw["rh_bar_vel"]; shape != nil && !given && raw["lh_bar_vel"] == nil {
		s, err := settingsFrom(raw)
		if err != nil {
			return fmt.Errorf("reading the settings: %w", err)
		}
		values, err := expandShape(piece, s, shape)
		if err != nil {
			return err
		}
		for key, v := range values {
			raw[key] = v
		}
	}

	// The changes asked for on the command line are made to the settings, so the
	// settings file written beside the MP3 says exactly what was played.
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
		bpm, ok := raw["tempo_bpm"].(float64)
		if !ok && len(times) == 0 { // no tempo in the settings: the piece's own, or 100
			if bpm = piece.BPM; bpm == 0 {
				bpm = 100
			}
			ok = true
		}
		if ok {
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
	if rh, ok, err := o.number("rh"); err != nil {
		return err
	} else if ok { // every played bar of the right hand
		order, _ := playingOrder(piece.score, s.PlayRepeats)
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
		out = filepath.Join(outFolder(), piece.Name+".mp3")
	}
	if !strings.HasSuffix(strings.ToLower(out), ".mp3") {
		return fmt.Errorf("%s: the audio is written as MP3; use a name ending .mp3", out)
	}
	base := strings.TrimSuffix(out, filepath.Ext(out))
	midi, saved := base+".mid", base+".played.json" // not .json: that name beside a score is its settings file
	midiOnly := o.named["midi"] != ""
	if midiOnly {
		err = free(o, midi, saved)
	} else {
		if err = needTools(); err == nil {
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
		hall = s.Style.Reverb // the player's room
	}
	if hall == "" && settingsPath != "" && o.named["player"] == "" {
		hall = "hall" // settings from before the reverb was recorded
	}
	if hall == "" {
		hall = defaultHall
	}
	peak := -1.0
	if s.PeakDB != nil {
		peak = *s.PeakDB
	}
	if err := renderAudio(midi, out, soundFontPath(), hall, peak); err != nil {
		return err
	}
	fmt.Printf("%s: %.0f s  ->  %s  (+ .mid and .played.json beside it)\n", what, length, out)
	return nil
}

func render(midi string, o options) error {
	if _, err := os.Stat(midi); err != nil {
		return err
	}
	out := o.named["out"]
	if out == "" {
		name := strings.TrimSuffix(filepath.Base(midi), filepath.Ext(midi))
		out = filepath.Join(outFolder(), name+".mp3")
	}
	if !strings.HasSuffix(strings.ToLower(out), ".mp3") {
		return fmt.Errorf("%s: the audio is written as MP3; use a name ending .mp3", out)
	}
	hall := o.named["hall"]
	if hall == "" {
		hall = defaultHall
	}
	if err := needTools(); err != nil {
		return err
	}
	if err := free(o, out); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := renderAudio(midi, out, soundFontPath(), hall, -1); err != nil {
		return err
	}
	fmt.Printf("%s  ->  %s  (reverb: %s)\n", midi, out, hall)
	return nil
}
