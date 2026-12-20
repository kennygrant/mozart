package main

import (
	"math"
	"path/filepath"
	"testing"
)

// The style rules stored in each published settings file, planned again, must give
// the beat times and bar loudness stored beside them, wherever those were made by the
// rules alone (some pieces were retimed by hand or from a recording afterwards).
func TestPlanMatchesThePublishedSettings(t *testing.T) {
	pieces, err := loadPieces()
	if err != nil {
		t.Fatal(err)
	}
	matched := 0 // on 20 Dec 2026: the Thema and Variations I and II; the others were retimed afterwards
	for _, name := range pieceOrder {
		s, _, err := loadSettings(filepath.Join("..", "..", "..", "music", "k265", "midi", "settings", "k265_"+name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		wantTimes, wantVel := s.BeatTimes, s.BarVel
		s.BeatTimes, s.BarVel = nil, nil // the stored tempo stays: some pieces were given their own
		times, vel, bpm, err := plan(pieces[name], s)
		if err != nil {
			t.Fatal(err)
		}
		worst, worstVel := 0.0, 0.0
		if len(times) != len(wantTimes) || len(vel) != len(wantVel) {
			worst = math.Inf(1)
		} else {
			for i := range times {
				worst = math.Max(worst, math.Abs(times[i]-wantTimes[i]))
			}
			for i := range vel {
				worstVel = math.Max(worstVel, math.Abs(vel[i]-wantVel[i]))
			}
		}
		t.Logf("%-6s tempo %.1f; beats %d/%d; furthest beat %.6f s; furthest bar loudness %.2f", name, bpm, len(times), len(wantTimes), worst, worstVel)
		if worst < 1e-9 && worstVel < 1e-9 {
			matched++
		} else if name == "thema" || name == "var1" || name == "var2" { // made by the rules alone
			t.Errorf("%s: planned beat times differ from the published ones by up to %g s, bar loudness by %g", name, worst, worstVel)
		}
	}
	if matched < 3 {
		t.Errorf("only %d of 13 pieces planned as published", matched)
	}
}

// The Mozart player file reads, and plans a piece from a MusicXML file.
func TestMozartPlayer(t *testing.T) {
	player, err := loadPlayer(filepath.Join("..", "..", "players", "mozart.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := settingsFrom(map[string]any{"style": player})
	if err != nil {
		t.Fatal(err)
	}
	piece, err := readMusicXML(filepath.Join("..", "..", "..", "music", "k265", "xml", "k265_thema.musicxml"))
	if err != nil {
		t.Fatal(err)
	}
	times, vel, bpm, err := plan(piece, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(times) != 97 || len(vel) != 48 || bpm != 120 || vel[2] != 5 || vel[3] != -8 || vel[10] != 5 {
		t.Errorf("planned %d beat times, %d bars, tempo %g, loudness %v", len(times), len(vel), bpm, vel[:12])
	}
	if s.Style.touch("melody", 0) != 0.82 || !s.playsStaccatoDots() || s.Style.Trills != "repeat" {
		t.Errorf("the player's touch was not read: %+v", s.Style)
	}
	s.BeatTimes, s.BarVel = times, vel
	if _, err := perform(piece, s, false); err != nil {
		t.Error(err)
	}
}
