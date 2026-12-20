package main

// The notes of a piece as written, and how they are written out for playing:
// repeats and jumps followed, tied notes joined.

import (
	"fmt"
	"sort"
)

// Piece is a piece of music as written, read from a MusicXML file (musicxml.go).
type Piece struct {
	Name   string // the file's name without its ending
	Title  string
	BPM    float64 // quarter notes a minute, if the score has a tempo mark (else 0)
	Time   string  // the time signature at the start, such as "2/4"
	Fifths int     // key signature: sharps (+) or flats (-); used for the note above in a trill
	score  []scoreBar
	tempos map[int]float64 // tempo marks: written bar (from 0) -> quarter notes a minute
}

// tempoScale is how much faster a written bar is than the start, from the tempo marks
// in the score (1 when there are none).
func (p *Piece) tempoScale(bar int) float64 {
	if len(p.tempos) == 0 || p.BPM <= 0 {
		return 1
	}
	tempo := p.BPM
	for b := 0; b <= bar; b++ {
		if v, ok := p.tempos[b]; ok {
			tempo = v
		}
	}
	return tempo / p.BPM
}

// beatsPerBar is the length of a full bar in quarter notes: 2 in 2/4, 3 in 3/4 and in 6/8.
func (p *Piece) beatsPerBar() float64 {
	var beats, unit float64
	if _, err := fmt.Sscanf(p.Time, "%g/%g", &beats, &unit); err != nil || beats <= 0 || unit <= 0 {
		return 2
	}
	return beats * 4 / unit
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
	Ornament string // "mordent", "inverted-mordent", "turn" or "inverted-turn"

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

// scoreBar is one written bar, both hands (0 = right, 1 = left), with its flags:
// "rs" repeat start, "re" repeat end, "e1" first ending, "e2" second ending,
// "pickup" an upbeat bar, and the jumps "dacapo", "dalsegno", "segno", "tocoda",
// "coda", "fine".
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

// barStarts gives, for a playing order, where each played bar starts (in quarter
// notes from the start), and one more: the end. Bars need not be the same length: an
// upbeat is shorter, and the time signature may change.
func barStarts(piece *Piece, order []int) []float64 {
	starts := make([]float64, 0, len(order)+1)
	at := 0
	for _, index := range order {
		starts = append(starts, float64(at)/ticksPerBeat)
		at += piece.score[index].hands[0].length
	}
	return append(starts, float64(at)/ticksPerBeat)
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
// voice of that hand. For K. 265 it gives what join_ties in scripts/k265/k265_build.py
// gives; change the two together.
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

// playingOrder writes out the repeats and jumps: the bar numbers in the order they are
// played, and the played bars (counted from 1, first and last) of every second pass.
// take says which repeats are played; nil means all of them.
//
// A da capo or dal segno is followed after the bar it stands in (played for the last
// time): back to the start or to the segno, then on without repeats to the Fine, or to
// the "to coda" mark and from there to the coda.
func playingOrder(bars []scoreBar, take []bool) (order []int, secondPasses [][2]int) {
	order, secondPasses = repeatsOrder(bars, take)
	jump := -1 // the place in order of the last playing of the bar with the D.C. or D.S.
	for p, index := range order {
		if bars[index].has("dacapo") || bars[index].has("dalsegno") {
			if jump < 0 || order[jump] == index {
				jump = p
			}
		}
	}
	if jump < 0 {
		return order, secondPasses
	}
	order = order[:jump+1]
	for i := len(secondPasses) - 1; i >= 0; i-- { // second passes cut off by the jump
		if secondPasses[i][0] > len(order) {
			secondPasses = secondPasses[:i]
		} else if secondPasses[i][1] > len(order) {
			secondPasses[i][1] = len(order)
		}
	}
	straight, _ := repeatsOrder(bars, make([]bool, len(sections(bars)))) // no repeats the second time
	find := func(flag string) int {
		for p, index := range straight {
			if bars[index].has(flag) {
				return p
			}
		}
		return -1
	}
	from := 0
	if bars[order[jump]].has("dalsegno") {
		if from = find("segno"); from < 0 {
			from = 0
		}
	}
	for p := from; p < len(straight); p++ {
		order = append(order, straight[p])
		bar := bars[straight[p]]
		if bar.has("fine") {
			break
		}
		if bar.has("tocoda") {
			if coda := find("coda"); coda > p {
				p = coda - 1
			}
		}
	}
	return order, secondPasses
}

// repeatsOrder writes out the repeats and first and second endings.
func repeatsOrder(bars []scoreBar, take []bool) (order []int, secondPasses [][2]int) {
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
