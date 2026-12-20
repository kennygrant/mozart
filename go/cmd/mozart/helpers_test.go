package main

import (
	"path/filepath"
	"testing"
)

// testPiece reads one of this repository's K. 265 pieces from its MusicXML file, and
// its published settings.
func testPiece(t *testing.T, name string) (*Piece, *Settings) {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "music", "k265")
	piece, err := readMusicXML(filepath.Join(dir, "xml", "k265_"+name+".musicxml"))
	if err != nil {
		t.Fatal(err)
	}
	s, _, err := loadSettings(filepath.Join(dir, "midi", "settings", "k265_"+name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return piece, s
}
