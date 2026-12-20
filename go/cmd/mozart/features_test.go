package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A small score with an upbeat, a change of time signature, a change of tempo, a
// mordent and a turn, and "D.C. al Fine". One part on two staves; the left hand
// holds one note a bar.
const featureScore = `<?xml version="1.0"?>
<score-partwise version="4.0"><part-list><score-part id="P1"><part-name>Piano</part-name></score-part></part-list>
<part id="P1">
<measure number="0" implicit="yes">
<attributes><divisions>4</divisions><key><fifths>0</fifths></key><time><beats>3</beats><beat-type>4</beat-type></time><staves>2</staves></attributes>
<direction><direction-type><metronome><beat-unit>quarter</beat-unit><per-minute>120</per-minute></metronome></direction-type></direction>
<note><pitch><step>G</step><octave>4</octave></pitch><duration>4</duration><voice>1</voice><staff>1</staff></note>
</measure>
<measure number="1">
<note><pitch><step>C</step><octave>5</octave></pitch><duration>12</duration><voice>1</voice><staff>1</staff><notations><ornaments><mordent/></ornaments></notations></note>
<backup><duration>12</duration></backup>
<note><pitch><step>C</step><octave>3</octave></pitch><duration>12</duration><voice>2</voice><staff>2</staff></note>
</measure>
<measure number="2">
<note><pitch><step>D</step><octave>5</octave></pitch><duration>12</duration><voice>1</voice><staff>1</staff></note>
<backup><duration>12</duration></backup>
<note><pitch><step>G</step><octave>2</octave></pitch><duration>12</duration><voice>2</voice><staff>2</staff></note>
<barline location="right"><bar-style>light-light</bar-style></barline>
<direction><direction-type><words>Fine</words></direction-type></direction>
</measure>
<measure number="3">
<attributes><time><beats>2</beats><beat-type>4</beat-type></time></attributes>
<direction><direction-type><metronome><beat-unit>quarter</beat-unit><per-minute>60</per-minute></metronome></direction-type><sound tempo="60"/></direction>
<note><pitch><step>E</step><octave>5</octave></pitch><duration>8</duration><voice>1</voice><staff>1</staff><notations><ornaments><turn/></ornaments></notations></note>
<backup><duration>8</duration></backup>
<note><pitch><step>C</step><octave>3</octave></pitch><duration>8</duration><voice>2</voice><staff>2</staff></note>
<direction><direction-type><words>D.C. al Fine</words></direction-type></direction>
</measure>
</part></score-partwise>`

func writeFeatureScore(t *testing.T) (plain, compressed string) {
	dir := t.TempDir()
	plain = filepath.Join(dir, "features.musicxml")
	if err := os.WriteFile(plain, []byte(featureScore), 0o644); err != nil {
		t.Fatal(err)
	}
	compressed = filepath.Join(dir, "features.mxl")
	f, err := os.Create(compressed)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container><rootfiles><rootfile full-path="score.xml"/></rootfiles></container>`,
		"score.xml":              featureScore,
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	return plain, compressed
}

func TestScoreFeatures(t *testing.T) {
	plain, compressed := writeFeatureScore(t)
	for _, path := range []string{plain, compressed} {
		p, err := readMusicXML(path)
		if err != nil {
			t.Fatal(err)
		}
		order, _ := playingOrder(p.score, nil)
		if got := fmt.Sprint(order); got != "[0 1 2 3 0 1 2]" { // upbeat, 1, 2 (Fine), 3 (D.C.), back to the start, to the Fine
			t.Errorf("%s: playing order %s", filepath.Base(path), got)
		}
		if got := fmt.Sprint(barStarts(p, order)); got != "[0 1 4 7 9 10 13 16]" { // bars of 1, 3, 3, 2, 1, 3, 3 beats
			t.Errorf("%s: bar starts %s", filepath.Base(path), got)
		}
		if got := fmt.Sprint(barNumbers(p.score)); got != "[0 1 2 3]" { // the upbeat is not counted
			t.Errorf("%s: bar numbers %s", filepath.Base(path), got)
		}
		if p.BPM != 120 || p.tempoScale(2) != 1 || p.tempoScale(3) != 0.5 {
			t.Errorf("%s: tempo %g, scale in bar 3 %g, in bar 4 %g", filepath.Base(path), p.BPM, p.tempoScale(2), p.tempoScale(3))
		}
		rh, _, _ := readHand(p, order, true)
		if len(rh) != 7 || rh[1].Ornament != "mordent" || rh[3].Ornament != "turn" || rh[4].Beat != 9 {
			t.Errorf("%s: right hand %+v", filepath.Base(path), rh)
		}
	}

	p, _ := readMusicXML(plain)
	s := &Settings{Style: Style{Trills: "all", Seed: 1}}
	events, err := perform(p, s, true)
	if err != nil {
		t.Fatal(err)
	}
	var notes []int // the right hand's keys, in order
	var times []float64
	for _, e := range events {
		if e.Kind == 1 && e.Pitch >= 60 {
			notes = append(notes, e.Pitch)
			times = append(times, e.Time)
		}
	}
	// G; the mordent C-B-C; D; the turn F-E-D-E; then from the start again, to the Fine
	want := "[67 72 71 72 74 77 76 74 76 67 72 71 72 74]"
	if got := fmt.Sprint(notes); got != want {
		t.Errorf("right hand: %s, want %s", got, want)
	}
	// bar 3 is at half the tempo: its two beats take as long as four at the start
	start3, start4 := -1.0, -1.0
	for i, n := range notes {
		if n == 77 && start3 < 0 {
			start3 = times[i]
		}
		if n == 67 && i > 0 && start4 < 0 {
			start4 = times[i]
		}
	}
	if d := start4 - start3; d < 1.8 {
		t.Errorf("bar 3 (two beats at 60) lasts %.2f s; at the starting tempo it would be 1 s", d)
	}

	// With the player's rules too: an upbeat and bars of different lengths plan without error.
	player, err := loadPlayer(filepath.Join("..", "..", "..", "players", "mozart.json"))
	if err != nil {
		t.Fatal(err)
	}
	ps, _ := settingsFrom(map[string]any{"style": player})
	times2, vel, _, err := plan(p, ps)
	if err != nil {
		t.Fatal(err)
	}
	if len(times2) != 17 || len(vel) != 7 {
		t.Errorf("planned %d beat times and %d bars; want 17 and 7", len(times2), len(vel))
	}
}

// MuseScore can leave a second ending open (no stop mark) when the next bar starts a
// new repeat. The forward repeat closes it.
func TestOpenEndingClosedByRepeat(t *testing.T) {
	bar := func(n int, barlines, note string) string {
		return fmt.Sprintf(`<measure number="%d">%s<note><pitch><step>%s</step><octave>4</octave></pitch><duration>4</duration><voice>1</voice></note></measure>`, n, barlines, note)
	}
	score := `<?xml version="1.0"?><score-partwise version="3.1"><part-list><score-part id="P1"><part-name>Piano</part-name></score-part></part-list><part id="P1">` +
		`<measure number="1"><attributes><divisions>4</divisions><time><beats>1</beats><beat-type>4</beat-type></time></attributes><note><pitch><step>C</step><octave>4</octave></pitch><duration>4</duration><voice>1</voice></note></measure>` +
		bar(2, `<barline location="left"><ending number="1" type="start"/></barline><barline location="right"><ending number="1" type="stop"/><repeat direction="backward"/></barline>`, "D") +
		bar(3, `<barline location="left"><ending number="2" type="start"/></barline>`, "E") +
		bar(4, `<barline location="left"><repeat direction="forward"/></barline>`, "F") +
		bar(5, `<barline location="right"><repeat direction="backward"/></barline>`, "G") +
		`</part></score-partwise>`
	path := filepath.Join(t.TempDir(), "open.musicxml")
	os.WriteFile(path, []byte(score), 0o644)
	p, err := readMusicXML(path)
	if err != nil {
		t.Fatal(err)
	}
	order, _ := playingOrder(p.score, nil)
	if got := fmt.Sprint(order); got != "[0 1 0 2 3 4 3 4]" {
		t.Errorf("playing order %s", got)
	}
}
