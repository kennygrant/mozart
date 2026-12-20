package main

// Reading the notes from a MusicXML file (the uncompressed kind, .musicxml or .xml).
//
// What is read: notes, chords and rests with their lengths; the voices of each hand;
// ties, grace notes, trills and staccato dots; dynamic marks (p, f, ...); repeats and
// first and second endings; the time signature, the key signature and a tempo mark.
// The two hands are either two parts (the first is the right hand) or one part
// written on two staves. Everything else in the file (slurs, beams, layout, fermatas,
// pedal marks, other ornaments) is passed over.

import (
	"encoding/xml"
	"fmt"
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
	Trill    *struct{} `xml:"notations>ornaments>trill-mark"`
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
	PerMinute string `xml:"direction-type>metronome>per-minute"`
	Sound     *struct {
		Tempo float64 `xml:"tempo,attr"`
	} `xml:"sound"`

	// barline
	Repeat *struct {
		Direction string `xml:"direction,attr"`
	} `xml:"repeat"`
	Ending *struct {
		Number string `xml:"number,attr"`
		Type   string `xml:"type,attr"`
	} `xml:"ending"`
}

type xmlScore struct {
	WorkTitle     string `xml:"work>work-title"`
	MovementTitle string `xml:"movement-title"`
	Parts         []struct {
		Measures []struct {
			Items []xmlItem `xml:",any"`
		} `xml:"measure"`
	} `xml:"part"`
}

// readMusicXML reads a piece from a MusicXML file.
func readMusicXML(path string) (*Piece, error) {
	if strings.HasSuffix(strings.ToLower(path), ".mxl") {
		return nil, fmt.Errorf("%s is a compressed MusicXML file; export it as uncompressed (.musicxml) and try again", path)
	}
	data, err := os.ReadFile(path)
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
					if piece.BPM == 0 {
						if item.Sound != nil && item.Sound.Tempo > 0 {
							piece.BPM = item.Sound.Tempo
						} else if v, err := strconv.ParseFloat(strings.TrimSpace(item.PerMinute), 64); err == nil && v > 0 {
							piece.BPM = v
						}
					}
				case "barline":
					if item.Repeat != nil {
						switch item.Repeat.Direction {
						case "forward":
							addFlag(bar, "rs")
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
						Grace: item.Grace != nil, Trill: item.Trill != nil, Staccato: item.Staccato != nil})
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
	return piece, nil
}

func addFlag(bar *scoreBar, flag string) {
	if !bar.has(flag) {
		bar.flags = append(bar.flags, flag)
	}
}
