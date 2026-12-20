package main

// Reading the notes from a MusicXML file (.musicxml or .xml, or compressed, .mxl).
//
// What is read: notes, chords and rests with their lengths; the voices of each hand;
// ties, grace notes, trills and staccato dots; dynamic marks (p, f, ...); repeats and
// first and second endings; an upbeat; da capo, dal segno, Fine and coda marks; the
// time signature, the key signature, tempo marks (changes too), and the ornaments
// trill, mordent and turn.
// The two hands are either two parts (the first is the right hand) or one part
// written on two staves. Everything else in the file (slurs, beams, layout, fermatas,
// pedal marks, other ornaments) is passed over.

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// xmlItem is any element directly inside a <measure>: a note, a move back or forward
// in time, a direction (dynamics, tempo), the attributes (key, time), or a barline.
type xmlItem struct {
	XMLName xml.Name

	// note
	Chord *struct{} `xml:"chord"`
	Grace *struct{} `xml:"grace"`
	Rest  *struct{} `xml:"rest"`
	Pitch *struct {
		Step   string  `xml:"step"`
		Alter  float64 `xml:"alter"`
		Octave int     `xml:"octave"`
	} `xml:"pitch"`
	Duration int    `xml:"duration"` // also of <backup> and <forward>
	Voice    string `xml:"voice"`
	Staff    int    `xml:"staff"`
	Ties     []struct {
		Type string `xml:"type,attr"`
	} `xml:"tie"`
	Orns *struct {
		Marks []struct{ XMLName xml.Name } `xml:",any"`
	} `xml:"notations>ornaments"`
	Staccato *struct{} `xml:"notations>articulations>staccato"`

	// attributes
	Divisions int    `xml:"divisions"`
	Fifths    *int   `xml:"key>fifths"`
	Beats     string `xml:"time>beats"`
	BeatType  string `xml:"time>beat-type"`

	// direction
	Dynamics *struct {
		Marks []struct{ XMLName xml.Name } `xml:",any"`
	} `xml:"direction-type>dynamics"`
	PerMinute string    `xml:"direction-type>metronome>per-minute"`
	Words     []string  `xml:"direction-type>words"`
	Segno     *struct{} `xml:"direction-type>segno"`
	Coda      *struct{} `xml:"direction-type>coda"`
	Sound     *xmlSound `xml:"sound"`
	xmlSound            // a <sound> standing on its own in the bar

	// barline
	Repeat *struct {
		Direction string `xml:"direction,attr"`
	} `xml:"repeat"`
	Ending *struct {
		Number string `xml:"number,attr"`
		Type   string `xml:"type,attr"`
	} `xml:"ending"`
}

// xmlSound is what a <sound> element says about playing: a tempo, and the jumps.
type xmlSound struct {
	Tempo    float64 `xml:"tempo,attr"`
	DaCapo   string  `xml:"dacapo,attr"`
	DalSegno string  `xml:"dalsegno,attr"`
	SegnoAt  string  `xml:"segno,attr"`
	CodaAt   string  `xml:"coda,attr"`
	ToCoda   string  `xml:"tocoda,attr"`
	Fine     string  `xml:"fine,attr"`
}

// tempo is the tempo (quarter notes a minute) a direction sets, or 0.
func (x xmlItem) tempo() float64 {
	if x.Sound != nil && x.Sound.Tempo > 0 {
		return x.Sound.Tempo
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(x.PerMinute), 64); err == nil && v > 0 {
		return v
	}
	return 0
}

// has says whether a note has the named ornament.
func (x xmlItem) has(ornament string) bool {
	if x.Orns != nil {
		for _, m := range x.Orns.Marks {
			if m.XMLName.Local == ornament {
				return true
			}
		}
	}
	return false
}

// ornament is the ornament other than a trill on a note: "mordent" (with the note
// below), "inverted-mordent" (the note above), "turn" or "inverted-turn"; or "".
func (x xmlItem) ornament() string {
	if x.Orns == nil {
		return ""
	}
	for _, m := range x.Orns.Marks {
		switch name := m.XMLName.Local; name {
		case "mordent", "inverted-mordent", "turn", "inverted-turn", "delayed-turn", "delayed-inverted-turn":
			return strings.TrimPrefix(name, "delayed-")
		}
	}
	return ""
}

// jumps gives the bar flags for the jump marks in a sound element and in words
// such as "D.C. al Fine".
func (x xmlItem) jumps() []string {
	var flags []string
	for _, sound := range []*xmlSound{x.Sound, &x.xmlSound} {
		if sound == nil {
			continue
		}
		for flag, value := range map[string]string{"dacapo": sound.DaCapo, "dalsegno": sound.DalSegno, "segno": sound.SegnoAt,
			"coda": sound.CodaAt, "tocoda": sound.ToCoda, "fine": sound.Fine} {
			if value != "" && value != "no" {
				flags = append(flags, flag)
			}
		}
	}
	if x.Segno != nil {
		flags = append(flags, "segno")
	}
	if x.Coda != nil {
		flags = append(flags, "coda")
	}
	for _, words := range x.Words {
		w := strings.ToLower(strings.Join(strings.Fields(words), " "))
		switch {
		case strings.Contains(w, "d.c.") || strings.Contains(w, "da capo"):
			flags = append(flags, "dacapo")
		case strings.Contains(w, "d.s.") || strings.Contains(w, "dal segno"):
			flags = append(flags, "dalsegno")
		case strings.Contains(w, "to coda") || strings.Contains(w, "al coda") && !strings.Contains(w, "d."):
			flags = append(flags, "tocoda")
		case w == "fine":
			flags = append(flags, "fine")
		}
	}
	return flags
}

type xmlScore struct {
	WorkTitle     string `xml:"work>work-title"`
	MovementTitle string `xml:"movement-title"`
	Parts         []struct {
		Measures []struct {
			Number   string    `xml:"number,attr"`
			Implicit string    `xml:"implicit,attr"`
			Items    []xmlItem `xml:",any"`
		} `xml:"measure"`
	} `xml:"part"`
}

// readMusicXML reads a piece from a MusicXML file.
func readMusicXML(path string) (*Piece, error) {
	var data []byte
	var err error
	if strings.HasSuffix(strings.ToLower(path), ".mxl") {
		data, err = readCompressed(path)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	var doc xmlScore
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: not MusicXML that can be read: %w", path, err)
	}
	if len(doc.Parts) == 0 {
		return nil, fmt.Errorf("%s: no parts found (is it a score-partwise MusicXML file?)", path)
	}
	if len(doc.Parts) > 2 {
		return nil, fmt.Errorf("%s has %d parts; mozart plays one piano: two parts (right hand, left hand) or one part on two staves", path, len(doc.Parts))
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	piece := &Piece{Name: name, Title: doc.MovementTitle, Time: "4/4"}
	if piece.Title == "" {
		piece.Title = doc.WorkTitle
	}
	if piece.Title == "" {
		piece.Title = name
	}

	twoParts := len(doc.Parts) == 2
	for pi, part := range doc.Parts {
		divisions := 1
		ending := "" // the ending (1 or 2) that is open across bars
		for mi, measure := range part.Measures {
			for len(piece.score) <= mi {
				piece.score = append(piece.score, scoreBar{})
			}
			bar := &piece.score[mi]
			if ending != "" {
				addFlag(bar, "e"+ending)
			}
			if mi == 0 && (measure.Implicit == "yes" || measure.Number == "0") {
				addFlag(bar, "pickup")
			}
			ticks := func(duration int) int { return duration * ticksPerBeat / divisions }
			type voiceKey struct {
				hand    int
				name    string
				segment int
			}
			var keys []voiceKey
			lines := map[voiceKey][]Note{}
			var last *voiceKey // the voice of the note before, for chords
			cursor, segment, longest := 0, 0, 0
			for _, item := range measure.Items {
				hand := pi
				if !twoParts && item.Staff == 2 {
					hand = 1
				}
				for _, flag := range item.jumps() {
					addFlag(bar, flag)
				}
				switch item.XMLName.Local {
				case "attributes":
					if item.Divisions > 0 {
						divisions = item.Divisions
					}
					if item.Fifths != nil && pi == 0 && mi == 0 {
						piece.Fifths = *item.Fifths
					}
					if item.Beats != "" && item.BeatType != "" && pi == 0 && mi == 0 {
						piece.Time = item.Beats + "/" + item.BeatType
					}
				case "backup":
					cursor -= ticks(item.Duration)
					segment++
					last = nil
				case "forward":
					cursor += ticks(item.Duration)
					last = nil
				case "direction":
					if item.Dynamics != nil && len(item.Dynamics.Marks) > 0 {
						bar.hands[hand].marks = append(bar.hands[hand].marks, Mark{at: cursor, Name: item.Dynamics.Marks[0].XMLName.Local})
					}
					if tempo := item.tempo(); tempo > 0 && pi == 0 {
						if piece.tempos == nil {
							piece.tempos = map[int]float64{}
						}
						if _, seen := piece.tempos[mi]; !seen {
							piece.tempos[mi] = tempo
						}
					}
				case "sound":
					if item.xmlSound.Tempo > 0 && pi == 0 {
						if piece.tempos == nil {
							piece.tempos = map[int]float64{}
						}
						if _, seen := piece.tempos[mi]; !seen {
							piece.tempos[mi] = item.xmlSound.Tempo
						}
					}
				case "barline":
					if item.Repeat != nil {
						switch item.Repeat.Direction {
						case "forward":
							addFlag(bar, "rs")
							if ending != "" { // an ending left open (no stop mark) ends where a new repeat starts
								removeFlag(bar, "e"+ending)
								ending = ""
							}
						case "backward":
							addFlag(bar, "re")
						}
					}
					if item.Ending != nil {
						number := strings.TrimSpace(strings.Split(item.Ending.Number, ",")[0])
						switch item.Ending.Type {
						case "start":
							if number == "1" || number == "2" {
								ending = number
								addFlag(bar, "e"+number)
							}
						case "stop", "discontinue":
							ending = ""
						}
					}
				case "note":
					length := ticks(item.Duration)
					if item.Grace != nil {
						length = 0
					}
					if item.Rest != nil || item.Pitch == nil {
						cursor += length
						longest = max(longest, cursor)
						last = nil
						continue
					}
					step, ok := semitone[strings.ToUpper(item.Pitch.Step + " ")[0]]
					if !ok {
						return nil, fmt.Errorf("%s, bar %d: bad pitch %q", path, mi+1, item.Pitch.Step)
					}
					pitch := 12*(item.Pitch.Octave+1) + step + int(item.Pitch.Alter)
					tied := false
					for _, t := range item.Ties {
						tied = tied || t.Type == "start"
					}
					if item.Chord != nil && last != nil { // another note of the chord just begun
						line := lines[*last]
						n := &line[len(line)-1]
						n.Pitches = append(n.Pitches, pitch)
						sort.Ints(n.Pitches)
						if tied {
							n.tiedPitches = append(n.tiedPitches, pitch)
						}
						continue
					}
					key := voiceKey{hand: hand, name: item.Voice}
					if item.Voice == "" {
						key.segment = segment
					}
					if _, seen := lines[key]; !seen {
						keys = append(keys, key)
					}
					lines[key] = append(lines[key], Note{at: cursor, ticks: length, Pitches: []int{pitch},
						Grace: item.Grace != nil, Trill: item.has("trill-mark"), Staccato: item.Staccato != nil, Ornament: item.ornament()})
					if tied {
						line := lines[key]
						line[len(line)-1].tiedPitches = []int{pitch}
					}
					last = &key
					cursor += length
				}
				longest = max(longest, cursor)
			}
			for _, key := range keys {
				bar.hands[key.hand].voices = append(bar.hands[key.hand].voices, lines[key])
			}
			if twoParts {
				bar.hands[pi].length = longest
			} else {
				bar.hands[0].length, bar.hands[1].length = longest, longest
			}
		}
	}
	if twoParts { // a hand with nothing written in a bar still takes the bar's time
		for i := range piece.score {
			h := &piece.score[i].hands
			h[0].length = max(h[0].length, h[1].length)
			h[1].length = h[0].length
		}
	}
	if len(piece.score) == 0 {
		return nil, fmt.Errorf("%s: no bars found", path)
	}
	if tempo, ok := k265Tempo[name]; ok && len(piece.tempos) == 0 {
		piece.BPM = tempo // this repository's K. 265 files have no tempo marks
	} else if tempo, ok := piece.tempos[0]; ok {
		piece.BPM = tempo
	} else if len(piece.tempos) > 0 { // the first mark comes later: it holds from the start
		first := len(piece.score)
		for bar := range piece.tempos {
			first = min(first, bar)
		}
		piece.BPM = piece.tempos[first]
	}
	return piece, nil
}

// readCompressed takes the score out of a compressed MusicXML file (.mxl, a zip file):
// the file named in its META-INF/container.xml, or else the first score in it.
func readCompressed(path string) ([]byte, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%s: not a compressed MusicXML file: %w", path, err)
	}
	defer z.Close()
	read := func(name string) []byte {
		for _, f := range z.File {
			if f.Name == name {
				if r, err := f.Open(); err == nil {
					defer r.Close()
					if data, err := io.ReadAll(r); err == nil {
						return data
					}
				}
			}
		}
		return nil
	}
	var container struct {
		Roots []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if xml.Unmarshal(read("META-INF/container.xml"), &container) == nil {
		for _, root := range container.Roots {
			if data := read(root.Path); data != nil {
				return data, nil
			}
		}
	}
	for _, f := range z.File {
		lower := strings.ToLower(f.Name)
		if !strings.HasPrefix(lower, "meta-inf/") && (strings.HasSuffix(lower, ".musicxml") || strings.HasSuffix(lower, ".xml")) {
			if data := read(f.Name); data != nil {
				return data, nil
			}
		}
	}
	return nil, fmt.Errorf("%s: no score found inside", path)
}

// k265Tempo is the tempo of each piece of K. 265 in this repository (quarter notes a
// minute, from scripts/k265/k265_data.py). Their MusicXML files carry no tempo mark.
var k265Tempo = map[string]float64{"k265_thema": 100, "k265_var1": 96, "k265_var2": 92, "k265_var3": 84, "k265_var4": 92,
	"k265_var5": 96, "k265_var6": 92, "k265_var7": 88, "k265_var8": 80, "k265_var9": 92, "k265_var10": 88, "k265_var11": 40,
	"k265_var12": 138}

func removeFlag(bar *scoreBar, flag string) {
	kept := bar.flags[:0]
	for _, f := range bar.flags {
		if f != flag {
			kept = append(kept, f)
		}
	}
	bar.flags = kept
}

func addFlag(bar *scoreBar, flag string) {
	if !bar.has(flag) {
		bar.flags = append(bar.flags, flag)
	}
}
