package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// With the small random variations switched off, this program must play every piece
// exactly as the Python scripts do (scripts/k265/humanize_style.py with its random
// numbers switched off the same way): the same keys at the same ticks with the same
// loudness. The table below is the count of events and a checksum of them, taken from
// the Python scripts on 20 Dec 2026 (after the tied notes were fixed), when they also
// reproduced the 13 published MIDI files byte for byte.
var reference = []struct {
	piece  string
	events int
	sum    string
}{
	{"thema", 394, "a470b28fbc862035"},
	{"var1", 876, "567bdb2601b918a6"},
	{"var2", 1098, "858b6ac536ad636f"},
	{"var3", 866, "15a312683e63e247"},
	{"var4", 920, "d4bdacb7f6110497"},
	{"var5", 480, "2e7d8191fa866d03"},
	{"var6", 1268, "0975f094fabcd3ea"},
	{"var7", 840, "e099f6768d40c4ed"},
	{"var8", 576, "41c9e3b98210f8b8"},
	{"var9", 512, "8a15ebc85dc12329"},
	{"var10", 794, "223407700bca3a6c"},
	{"var11", 1372, "0219d302dfbff5fa"},
	{"var12", 2208, "830060e478887956"},
}

func TestPlaysLikeThePythonScripts(t *testing.T) {
	pieces, err := loadPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range reference {
		path := filepath.Join("..", "..", "..", "music", "k265", "midi", "settings", "k265_"+want.piece+".json")
		s, _, err := loadSettings(path)
		if err != nil {
			t.Fatal(err)
		}
		events, err := perform(pieces[want.piece], s, true)
		if err != nil {
			t.Fatal(err)
		}
		lines := make([]string, len(events))
		for i, e := range events {
			tick := int64(math.RoundToEven(e.Time * 2 * ticksPerQuarter))
			switch {
			case e.Pedal:
				lines[i] = fmt.Sprintf("%d pedal 64 %d", tick, e.Velocity)
			case e.Kind == 1:
				lines[i] = fmt.Sprintf("%d down %d %d", tick, e.Pitch, e.Velocity)
			default:
				lines[i] = fmt.Sprintf("%d up %d 0", tick, e.Pitch)
			}
		}
		sort.Strings(lines)
		sum := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(lines, "\n"))))[:16]
		if len(events) != want.events || sum != want.sum {
			t.Errorf("%s: %d events, checksum %s; the Python scripts give %d events, checksum %s",
				want.piece, len(events), sum, want.events, want.sum)
		}
	}
}

func TestNoteLengths(t *testing.T) {
	for text, want := range map[string]int{"4": ticksPerBeat, "8.": ticksPerBeat * 3 / 4, "8t": ticksPerBeat / 3, "16": ticksPerBeat / 4, "2.": 3 * ticksPerBeat, "32t": ticksPerBeat / 12} {
		if got, err := noteTicks(text); err != nil || got != want {
			t.Errorf("noteTicks(%q) = %d, %v; want %d", text, got, err, want)
		}
	}
	for name, want := range map[string]int{"C4": 60, "F#4": 66, "Bb3": 58, "A0": 21} {
		if got, err := midiPitch(name); err != nil || got != want {
			t.Errorf("midiPitch(%q) = %d, %v; want %d", name, got, err, want)
		}
	}
}
