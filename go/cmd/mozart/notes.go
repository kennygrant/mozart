package main

// The notes of K. 265 and how they are read.
//
// notes.json holds every piece as bars of text, one string per hand:
//
//	pitch/dur[mods]   pitch = C5, F#4, Bb3, a chord C4+E4, a rest r (or x, a hidden rest)
//	dur  = 1 2 4 8 16 32 64, optional '.' (dotted), optional 't' (triplet): 8. 16 8t
//	mods = '~' trill, '_' tied to the next note, '^' fermata, 'g' grace note
//	!p !f !fp         a dynamic mark at that point;  " | " separates two voices in a bar
//
// Bar flags: "rs" repeat start, "re" repeat end, "e1" first ending, "e2" second ending.
// The file is a copy of the notes in scripts/k265/k265_data.py.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

//go:embed notes.json
var notesJSON []byte

// Bar is one written bar: the text of each hand, and its flags.
type Bar struct {
	RH    string   `json:"rh"`
	LH    string   `json:"lh"`
	Flags []string `json:"flags"`
}

func (b Bar) has(flag string) bool {
	for _, f := range b.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

// Piece is the Thema or one variation, as written.
type Piece struct {
	Name        string  `json:"name"`
	Title       string  `json:"title"`
	BPM         float64 `json:"bpm"`
	Time        string  `json:"time"`
	BeatsPerBar int     `json:"beats_per_bar"`
	Tonic       string  `json:"tonic"`
	GentleStart bool    `json:"gentle_start"`
	Bars        []Bar   `json:"bars"`
}

// pieceOrder is the order of the set.
var pieceOrder = []string{"thema", "var1", "var2", "var3", "var4", "var5", "var6", "var7", "var8", "var9", "var10", "var11", "var12"}

func loadPieces() (map[string]*Piece, error) {
	pieces := map[string]*Piece{}
	if err := json.Unmarshal(notesJSON, &pieces); err != nil {
		return nil, fmt.Errorf("reading the notes: %w", err)
	}
	return pieces, nil
}

// Note is one note or chord as it will be played: where it starts (in quarter notes
// from the start of the piece, repeats written out), how long it is written, its pitches.
type Note struct {
	Beat    float64
	Length  float64 // in quarter notes; 0 for a grace note
	Pitches []int   // MIDI numbers
	Grace   bool
	Trill   bool

	// used while reading
	at, ticks int    // place and length in ticks (768 to a quarter), so that sums are exact
	names     string // the pitches as written, to tell tied notes
	rest      bool
	voice     int  // which voice of which played bar it is written in
	tied      bool // tied to the next note of the same pitches
	gone      bool // joined to the note before it
}

// Mark is a dynamic mark (p, f, ...) and where it stands.
type Mark struct {
	Beat float64
	Name string
}

const ticksPerBeat = 768 // divisible by every note length used, triplets and dots included

var semitone = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// midiPitch turns "F#4" or "Bb3" into a MIDI number (C4 = 60).
func midiPitch(name string) (int, error) {
	if len(name) < 2 {
		return 0, fmt.Errorf("bad pitch %q", name)
	}
	step, ok := semitone[name[0]]
	octave := int(name[len(name)-1] - '0')
	if !ok || octave < 0 || octave > 9 {
		return 0, fmt.Errorf("bad pitch %q", name)
	}
	for _, c := range name[1 : len(name)-1] {
		switch c {
		case '#':
			step++
		case 'b', '-':
			step--
		default:
			return 0, fmt.Errorf("bad pitch %q", name)
		}
	}
	return 12*(octave+1) + step, nil
}

var baseTicks = map[string]int{"1": 4 * ticksPerBeat, "2": 2 * ticksPerBeat, "4": ticksPerBeat, "8": ticksPerBeat / 2,
	"16": ticksPerBeat / 4, "32": ticksPerBeat / 8, "64": ticksPerBeat / 16}

// noteTicks turns "8.", "16" or "8t" into a length in ticks.
func noteTicks(s string) (int, error) {
	triplet := strings.HasSuffix(s, "t")
	s = strings.TrimSuffix(s, "t")
	dots := strings.Count(s, ".")
	length, ok := baseTicks[strings.ReplaceAll(s, ".", "")]
	if !ok {
		return 0, fmt.Errorf("bad note length %q", s)
	}
	add := length
	for i := 0; i < dots; i++ {
		add /= 2
		length += add
	}
	if triplet {
		length = length * 2 / 3
	}
	return length, nil
}

// readVoice reads one voice of one bar. It returns the notes and rests, and the marks,
// with their place inside the bar, and the length of the voice (in ticks).
func readVoice(text string) (notes []Note, marks []Mark, length int, err error) {
	at := 0
	for _, token := range strings.Fields(text) {
		if strings.HasPrefix(token, "!") {
			marks = append(marks, Mark{Beat: float64(at), Name: token[1:]})
			continue
		}
		pitch, dur, found := strings.Cut(token, "/")
		if !found {
			return nil, nil, 0, fmt.Errorf("bad note %q", token)
		}
		mods := ""
		for len(dur) > 0 && strings.ContainsRune("~_^g", rune(dur[len(dur)-1])) {
			mods += dur[len(dur)-1:]
			dur = dur[:len(dur)-1]
		}
		written, err := noteTicks(dur)
		if err != nil {
			return nil, nil, 0, err
		}
		n := Note{at: at, ticks: written, names: pitch, Grace: strings.Contains(mods, "g"),
			Trill: strings.Contains(mods, "~"), rest: pitch == "r" || pitch == "x"}
		n.tied = strings.Contains(mods, "_")
		if n.Grace {
			n.ticks = 0
		}
		if !n.rest {
			for _, name := range strings.Split(pitch, "+") {
				p, err := midiPitch(name)
				if err != nil {
					return nil, nil, 0, err
				}
				n.Pitches = append(n.Pitches, p)
			}
		}
		notes = append(notes, n)
		at += n.ticks
	}
	return notes, marks, at, nil
}

// readHand writes out one hand of a piece in playing order (a list of bar numbers):
// every note at its place in the whole piece, tied notes joined into one.
func readHand(piece *Piece, order []int, right bool) ([]Note, []Mark, error) {
	var all []Note // notes and rests, bar by bar, voice by voice
	var marks []Mark
	start := 0
	for position, index := range order {
		text := piece.Bars[index].LH
		if right {
			text = piece.Bars[index].RH
		}
		barLength := 0
		for v, voice := range strings.Split(text, "|") {
			ns, ms, length, err := readVoice(voice)
			if err != nil {
				return nil, nil, fmt.Errorf("%s, bar %d: %w", piece.Title, index+1, err)
			}
			for _, n := range ns {
				n.at += start
				n.voice = position<<8 | v
				all = append(all, n)
			}
			for _, m := range ms {
				m.Beat = (m.Beat + float64(start)) / ticksPerBeat
				marks = append(marks, m)
			}
			barLength = max(barLength, length)
		}
		start += barLength
	}
	joinTies(all)
	var notes []Note
	for _, n := range all {
		if n.rest || n.gone {
			continue
		}
		n.Beat, n.Length = float64(n.at)/ticksPerBeat, float64(n.ticks)/ticksPerBeat
		notes = append(notes, n)
	}
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].at < notes[j].at })
	return notes, marks, nil
}

// joinTies joins every tied note to the note it is tied to: one long note in place of
// the two (or more), and the notes taken in are marked "gone". The tied-to note is the
// next note of the same pitches that starts exactly where the tied note ends, in the
// same voice if there is one, else in another voice of that hand. It does what
// join_ties in scripts/k265/k265_build.py does; change the two together.
func joinTies(all []Note) {
	var sounding []int // notes (not rests, not grace notes), as written
	for i := range all {
		if !all[i].rest && !all[i].Grace {
			sounding = append(sounding, i)
		}
	}
	byTime := append([]int{}, sounding...)
	sort.SliceStable(byTime, func(a, b int) bool { return all[byTime[a]].at < all[byTime[b]].at })
	for _, i := range byTime {
		if all[i].gone || !all[i].tied {
			continue
		}
		for last := i; all[last].tied; {
			end := all[i].at + all[i].ticks
			next := -1
			for _, k := range sounding { // the same voice first, else the first other
				if k == i || all[k].gone || all[k].names != all[i].names || all[k].at != end {
					continue
				}
				if next < 0 || all[k].voice == all[last].voice && all[next].voice != all[last].voice {
					next = k
				}
			}
			if next < 0 {
				break
			}
			all[i].ticks += all[next].ticks
			all[next].gone = true
			last = next
		}
	}
}

// section is one repeated section of a piece: its first and last bar, and the bars
// of its first and second endings.
type section struct {
	start, end int
	e1, e2     []int
}

func sections(bars []Bar) []section {
	var out []section
	start := 0
	for i := 0; i < len(bars); {
		if bars[i].has("rs") {
			start = i
		}
		if bars[i].has("re") {
			s := section{start: start, end: i}
			for j := start; j <= i; j++ {
				if bars[j].has("e1") {
					s.e1 = append(s.e1, j)
				}
			}
			j := i + 1
			for j < len(bars) && bars[j].has("e2") {
				s.e2 = append(s.e2, j)
				j++
			}
			out = append(out, s)
			i, start = j, j
			continue
		}
		i++
	}
	return out
}

func contains(list []int, x int) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}

// playingOrder writes out the repeats: the bar numbers in the order they are played,
// and the played bars (counted from 1, first and last) of every second pass.
// take says which repeats are played; nil means all of them.
func playingOrder(bars []Bar, take []bool) (order []int, secondPasses [][2]int) {
	secs := sections(bars)
	k := 0
	for i := 0; i < len(bars); {
		if k < len(secs) && i == secs[k].start {
			s := secs[k]
			var body []int
			for j := s.start; j <= s.end; j++ {
				if !contains(s.e1, j) {
					body = append(body, j)
				}
			}
			second := append(append([]int{}, body...), s.e2...)
			if take == nil || (k < len(take) && take[k]) {
				for j := s.start; j <= s.end; j++ {
					order = append(order, j)
				}
				secondPasses = append(secondPasses, [2]int{len(order) + 1, len(order) + len(second)})
			}
			order = append(order, second...)
			if len(s.e2) > 0 {
				i = s.e2[len(s.e2)-1] + 1
			} else {
				i = s.end + 1
			}
			k++
			continue
		}
		order = append(order, i)
		i++
	}
	return order, secondPasses
}
