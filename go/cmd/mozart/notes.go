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

// Piece is a piece of music as written: one of the built-in ones, or one read from a MusicXML file.
type Piece struct {
	Name        string  `json:"name"`
	Title       string  `json:"title"`
	BPM         float64 `json:"bpm"`
	Time        string  `json:"time"`
	BeatsPerBar int     `json:"beats_per_bar"`
	Tonic       string  `json:"tonic"`
	GentleStart bool    `json:"gentle_start"`
	Bars        []Bar   `json:"bars"`

	Fifths int        // key signature: sharps (+) or flats (-); used for the note above in a trill
	score  []scoreBar // the bars, read from the text above or from a MusicXML file
}

// beatsPerBar is the length of a full bar in quarter notes: 2 in 2/4, 3 in 3/4 and in 6/8.
func (p *Piece) beatsPerBar() float64 {
	var beats, unit float64
	if _, err := fmt.Sscanf(p.Time, "%g/%g", &beats, &unit); err != nil || beats <= 0 || unit <= 0 {
		return 2
	}
	return beats * 4 / unit
}

// pieceOrder is the order of the set.
var pieceOrder = []string{"thema", "var1", "var2", "var3", "var4", "var5", "var6", "var7", "var8", "var9", "var10", "var11", "var12"}

func loadPieces() (map[string]*Piece, error) {
	pieces := map[string]*Piece{}
	if err := json.Unmarshal(notesJSON, &pieces); err != nil {
		return nil, fmt.Errorf("reading the notes: %w", err)
	}
	for _, p := range pieces {
		if err := p.readBars(); err != nil {
			return nil, err
		}
	}
	return pieces, nil
}

// Note is one note or chord as it will be played: where it starts (in quarter notes
// from the start of the piece, repeats written out), how long it is written, its pitches.
type Note struct {
	Beat     float64
	Length   float64 // in quarter notes; 0 for a grace note
	Pitches  []int   // MIDI numbers
	Grace    bool
	Trill    bool
	Staccato bool

	// used while reading
	at, ticks   int   // place and length in ticks, so that sums are exact
	voice       int   // which voice of which played bar it is written in
	tied        bool  // tied to the next note of the same pitches (all the notes of a chord)
	tiedPitches []int // or only these notes of a chord
}

// Mark is a dynamic mark (p, f, ...) and where it stands.
type Mark struct {
	Beat float64
	Name string
	at   int
}

// handBar is one hand's part of one written bar: its voices, each a line of notes
// placed from the start of the bar, its dynamic marks, and its length.
type handBar struct {
	voices [][]Note
	marks  []Mark
	length int
}

// scoreBar is one written bar, both hands (0 = right, 1 = left), with its flags.
type scoreBar struct {
	hands [2]handBar
	flags []string
}

func (b scoreBar) has(flag string) bool {
	for _, f := range b.flags {
		if f == flag {
			return true
		}
	}
	return false
}

// ticksPerBeat is the number of ticks to a quarter note. It is divisible by every
// note length likely to be met: down to 256th notes, with triplets, quintuplets
// and septuplets, and dots.
const ticksPerBeat = 26880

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

// readVoice reads one voice of one bar of the built-in notes. It returns the notes
// and the marks with their place inside the bar, and the length of the voice (in ticks).
func readVoice(text string) (notes []Note, marks []Mark, length int, err error) {
	at := 0
	for _, token := range strings.Fields(text) {
		if strings.HasPrefix(token, "!") {
			marks = append(marks, Mark{at: at, Name: token[1:]})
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
		grace := strings.Contains(mods, "g")
		if grace {
			written = 0
		}
		if pitch != "r" && pitch != "x" { // rests only take up time
			n := Note{at: at, ticks: written, Grace: grace,
				Trill: strings.Contains(mods, "~"), tied: strings.Contains(mods, "_")}
			for _, name := range strings.Split(pitch, "+") {
				p, err := midiPitch(name)
				if err != nil {
					return nil, nil, 0, err
				}
				n.Pitches = append(n.Pitches, p)
			}
			sort.Ints(n.Pitches)
			notes = append(notes, n)
		}
		at += written
	}
	return notes, marks, at, nil
}

// readBars turns the built-in notes of a piece (text) into bars.
func (p *Piece) readBars() error {
	if p.score != nil {
		return nil
	}
	for index, bar := range p.Bars {
		sb := scoreBar{flags: bar.Flags}
		for h, text := range []string{bar.RH, bar.LH} {
			for _, voice := range strings.Split(text, "|") {
				ns, ms, length, err := readVoice(voice)
				if err != nil {
					return fmt.Errorf("%s, bar %d: %w", p.Title, index+1, err)
				}
				sb.hands[h].voices = append(sb.hands[h].voices, ns)
				sb.hands[h].marks = append(sb.hands[h].marks, ms...)
				sb.hands[h].length = max(sb.hands[h].length, length)
			}
		}
		p.score = append(p.score, sb)
	}
	return nil
}

// readHand writes out one hand of a piece in playing order (a list of bar numbers):
// every note at its place in the whole piece, tied notes joined into one.
func readHand(piece *Piece, order []int, right bool) ([]Note, []Mark, error) {
	hand := 1
	if right {
		hand = 0
	}
	var all []Note // bar by bar, voice by voice
	var marks []Mark
	start := 0
	for position, index := range order {
		bar := piece.score[index].hands[hand]
		for v, voice := range bar.voices {
			for _, n := range voice {
				n.at += start
				n.voice = position<<8 | v
				all = append(all, n)
			}
		}
		for _, m := range bar.marks {
			m.Beat = float64(m.at+start) / ticksPerBeat
			marks = append(marks, m)
		}
		start += bar.length
	}
	var notes []Note
	for _, n := range joinTies(all) {
		n.Beat, n.Length = float64(n.at)/ticksPerBeat, float64(n.ticks)/ticksPerBeat
		notes = append(notes, n)
	}
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].at < notes[j].at })
	return notes, marks, nil
}

// joinTies joins every tied note to the note it is tied to: one long note in place of
// the two (or more). It works pitch by pitch, so a tie may lead into one note of a
// chord, or out of one. The tied-to note is the next note of that pitch that starts
// exactly where the tied note ends, in the same voice if there is one, else in another
// voice of that hand. For the built-in notes it does what join_ties in
// scripts/k265/k265_build.py does; change the two together.
//
// It returns the notes with the ties joined. A chord whose notes end up with
// different lengths comes back as separate notes.
func joinTies(all []Note) []Note {
	type atom struct { // one pitch of one note
		note, pitch int
		ticks       int
		tied, gone  bool
	}
	var atoms []atom
	for i, n := range all {
		if n.Grace {
			continue
		}
		for _, p := range n.Pitches {
			atoms = append(atoms, atom{note: i, pitch: p, ticks: n.ticks, tied: n.tied || contains(n.tiedPitches, p)})
		}
	}
	byTime := make([]int, len(atoms))
	for i := range byTime {
		byTime[i] = i
	}
	sort.SliceStable(byTime, func(a, b int) bool { return all[atoms[byTime[a]].note].at < all[atoms[byTime[b]].note].at })
	for _, i := range byTime {
		if atoms[i].gone || !atoms[i].tied {
			continue
		}
		for last := i; atoms[last].tied; {
			end := all[atoms[i].note].at + atoms[i].ticks
			next := -1
			for k := range atoms { // the same voice first, else the first other
				if k == i || atoms[k].gone || atoms[k].pitch != atoms[i].pitch || all[atoms[k].note].at != end {
					continue
				}
				if next < 0 || all[atoms[k].note].voice == all[atoms[last].note].voice && all[atoms[next].note].voice != all[atoms[last].note].voice {
					next = k
				}
			}
			if next < 0 {
				break
			}
			atoms[i].ticks += atoms[next].ticks
			atoms[next].gone = true
			last = next
		}
	}

	// Put the pitches back into notes: those of one note that kept the same length stay together.
	lengths := map[int]map[int][]int{} // note -> length -> pitches
	for _, a := range atoms {
		if a.gone {
			continue
		}
		if lengths[a.note] == nil {
			lengths[a.note] = map[int][]int{}
		}
		lengths[a.note][a.ticks] = append(lengths[a.note][a.ticks], a.pitch)
	}
	var out []Note
	for i, n := range all {
		if n.Grace {
			out = append(out, n)
			continue
		}
		var ticks []int
		for t := range lengths[i] {
			ticks = append(ticks, t)
		}
		sort.Ints(ticks)
		for _, t := range ticks {
			part := n
			part.ticks, part.Pitches = t, lengths[i][t]
			out = append(out, part)
		}
	}
	return out
}

// section is one repeated section of a piece: its first and last bar, and the bars
// of its first and second endings.
type section struct {
	start, end int
	e1, e2     []int
}

func sections(bars []scoreBar) []section {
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
func playingOrder(bars []scoreBar, take []bool) (order []int, secondPasses [][2]int) {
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
