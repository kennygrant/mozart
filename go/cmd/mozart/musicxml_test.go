package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A file of the other usual shape: one part on two staves, with a tempo mark.
func TestMusicXMLOnePartTwoStaves(t *testing.T) {
	const file = `<?xml version="1.0"?>
<score-partwise version="4.0"><part-list><score-part id="P1"><part-name>Piano</part-name></score-part></part-list>
<part id="P1"><measure number="1">
<attributes><divisions>2</divisions><key><fifths>1</fifths></key><time><beats>4</beats><beat-type>4</beat-type></time><staves>2</staves></attributes>
<direction><direction-type><metronome><beat-unit>quarter</beat-unit><per-minute>90</per-minute></metronome></direction-type><staff>1</staff></direction>
<note><pitch><step>F</step><alter>1</alter><octave>4</octave></pitch><duration>2</duration><voice>1</voice><staff>1</staff><notations><ornaments><trill-mark/></ornaments></notations></note>
<note><pitch><step>A</step><octave>4</octave></pitch><duration>6</duration><voice>1</voice><staff>1</staff></note>
<note><chord/><pitch><step>D</step><octave>5</octave></pitch><duration>6</duration><voice>1</voice><staff>1</staff></note>
<backup><duration>8</duration></backup>
<note><pitch><step>D</step><octave>3</octave></pitch><duration>8</duration><voice>5</voice><staff>2</staff></note>
</measure></part></score-partwise>`
	path := filepath.Join(t.TempDir(), "small.musicxml")
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := readMusicXML(path)
	if err != nil {
		t.Fatal(err)
	}
	rh, _, _ := readHand(p, []int{0}, true)
	lh, _, _ := readHand(p, []int{0}, false)
	got := fmt.Sprintf("%s %g %d %g %d %d", p.Time, p.BPM, p.Fifths, p.beatsPerBar(), len(rh), len(lh))
	if got != "4/4 90 1 4 2 1" {
		t.Fatalf("time, tempo, key, beats, notes in each hand = %s", got)
	}
	if rh[0].Pitches[0] != 66 || !rh[0].Trill || rh[0].Length != 1 || fmt.Sprint(rh[1].Pitches) != "[69 74]" || rh[1].Beat != 1 || rh[1].Length != 3 {
		t.Errorf("right hand read as %+v", rh)
	}
	if lh[0].Pitches[0] != 50 || lh[0].Length != 4 {
		t.Errorf("left hand read as %+v", lh)
	}
	if up := upperNeighbour(66, p.Fifths); up != 67 { // F sharp trills with G in G major
		t.Errorf("note above F sharp in G major = %d", up)
	}
	if up := upperNeighbour(64, p.Fifths); up != 66 { // E trills with F sharp
		t.Errorf("note above E in G major = %d", up)
	}
	if _, err := perform(p, &Settings{Style: Style{Trills: "all", Seed: 1}}, false); err != nil {
		t.Error(err)
	}
}
