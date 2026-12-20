package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// The Thema's and Variation I's published settings keep the shape they were made with
// beside the bar-by-bar values it gave. Expanding the shape again must give the same.
func TestShapeMatchesThePublishedSettings(t *testing.T) {
	for _, name := range []string{"thema", "var1"} {
		piece, _ := testPiece(t, name)
		s, raw, err := loadSettings(filepath.Join("..", "..", "..", "music", "k265", "midi", "settings", "k265_"+name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		shape, err := readShape(raw)
		if err != nil || shape == nil {
			t.Fatalf("%s: no shape read: %v", name, err)
		}
		got, err := expandShape(piece, s, shape)
		if err != nil {
			t.Fatal(err)
		}
		for key, value := range got {
			a, _ := json.Marshal(value)
			b, _ := json.Marshal(raw[key])
			var x, y any
			json.Unmarshal(a, &x)
			json.Unmarshal(b, &y)
			ja, _ := json.Marshal(x)
			jb, _ := json.Marshal(y)
			if string(ja) != string(jb) {
				t.Errorf("%s %s:\n got  %s\n want %s", name, key, ja, jb)
			}
		}
		for _, key := range []string{"rh_bar_vel", "lh_bar_vel", "staccato_bars", "trill_bars", "art_bars", "staccato_art", "last_bar_art", "vel_floor"} {
			if _, inFile := raw[key]; inFile {
				if _, made := got[key]; !made {
					t.Errorf("%s: %s is in the published settings but was not made from the shape", name, key)
				}
			}
		}
	}
}

// From the MusicXML alone, with the lessons file as the player and only the shape as
// the piece's settings, the plan gives the published beat times and loudness.
func TestRebuiltFromPlayerAndShape(t *testing.T) {
	player, err := loadPlayer(filepath.Join("..", "..", "..", "scripts", "k265", "ligoratti_lessons.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"thema", "var1"} {
		piece, published := testPiece(t, name)
		_, raw, _ := loadSettings(filepath.Join("..", "..", "..", "music", "k265", "midi", "settings", "k265_"+name+".json"))
		shape, _ := readShape(raw)
		style := map[string]any{}
		for k, v := range player {
			style[k] = v
		}
		for k, v := range shape.RulesOverride {
			style[k] = v
		}
		s, _ := settingsFrom(map[string]any{"style": style})
		times, vel, bpm, err := plan(piece, s)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := json.Marshal([]any{times, vel, bpm})
		b, _ := json.Marshal([]any{published.BeatTimes, published.BarVel, published.TempoBPM})
		if string(a) != string(b) {
			t.Errorf("%s: the plan differs from the published settings", name)
		}
	}
}
