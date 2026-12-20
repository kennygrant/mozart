# Example: Greensleeves

A first piece from outside this repository, played by `mozart` with the Mozart player file.

| File | What it is |
|---|---|
| `greensleeves.musicxml` | The notes as written: the traditional tune in a piano arrangement, exported from MuseScore 3.5 (one part on two staves, 3/4, 33 bars) |
| `greensleeves.pdf` | That score, engraved from the MusicXML with Verovio |
| `greensleeves.mp3` | The performance |
| `greensleeves.mid` | The performance as MIDI: every note as played |
| `greensleeves.played.json` | A complete settings file of what was played: the player's rules, the moment of every beat, the loudness of every bar |

There is no settings file of its own (`greensleeves.json`): everything comes from
`players/mozart.json` (at the top of the repository). To make the same files again, from the `go` folder:

```bash
bin/mozart play examples/greensleeves/greensleeves.musicxml --player ../players/mozart.json --out examples/greensleeves/greensleeves.mp3 --overwrite
```

The small random variations come from a fixed seed, so the MIDI comes out the same each time.
To shape it further, write `examples/greensleeves/greensleeves.json` beside the score; it is picked
up without `--settings`.
