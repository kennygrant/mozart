# mozart: the playing, as one Go program

`mozart` plays the Thema and the twelve variations from this repository's settings files, and
lets you change a performance from the command line. It is a Go version of the playing scripts
in `scripts/k265`. The Python scripts are unchanged; they still build the scores and the
MusicXML.

## Install

You need [Go](https://go.dev/dl/) (1.21 or later) and two other programs, FluidSynth and ffmpeg:

```bash
brew install fluidsynth ffmpeg       # on a Mac
cd go
go build -o mozart ./cmd/mozart      # makes the program go/mozart
./mozart soundfont                   # fetches the piano sound (32 MB), once
```

`go install ./cmd/mozart` (run in `go/`) puts it in `~/go/bin` instead, so that plain `mozart` works
if that folder is on your PATH. Either way, run it from anywhere inside the repository: it finds
`music/k265` by looking upwards.

## Use

```bash
./mozart list                                   # the pieces: thema, var1 ... var12
./mozart play thema                             # as published
./mozart play var5 --tempo 0.9                  # a tenth slower
./mozart play var11 --lh -5 --hall concert      # left hand softer, a smaller room
./mozart play all                               # every piece
./mozart render ../music/k265/midi/k265_thema.mid --hall hall    # any MIDI file, same piano
```

`play` writes three files into `music/k265/out/` (ignored by git): the MP3, the MIDI, and the
settings it used (a `.json` file). Nothing is replaced unless you add `--overwrite`.

| Option | What it does |
|---|---|
| `--tempo 0.9` | Slower (below 1) or faster (above 1) |
| `--lh -5`, `--rh 4` | That hand softer (-) or louder (+); 3.5 is about 1 dB |
| `--hall concert` | The room: `hall`, `concert`, `concert_big` (the usual one) or `concert_wet` |
| `--seed 3` | Different small random variations |
| `--settings FILE` | Play from this settings file instead of the published one |
| `--midi` | Write only the MIDI (FluidSynth and ffmpeg are not needed) |
| `--out FILE` | The MP3 to write |
| `--overwrite` | Replace files that exist |

To shape a performance further than the options allow, copy a settings file that `play` wrote,
edit it (the loudness of each bar is `bar_vel`, the moment of each beat is `beat_times`, and so
on; the fields are described at the top of `cmd/mozart/perform.go`), and play it with `--settings`.

## How close it is to the Python scripts

- **The playing.** With the small random variations switched off in both, this program and the
  Python scripts give the same performance for all 13 pieces: the same keys at the same moments
  with the same loudness. `go test ./...` checks this. In normal use the random variations
  (a few milliseconds, a few steps of loudness, the number of turns in a trill) come from Go's
  random numbers, so a performance is close to the published one but not identical.
- **The sound.** The published MIDI rendered by this program has the same length and level as
  the published MP3 (within about 1 dB), with the same piano. The hall is made from random noise,
  so it is not sample for sample the same.
- **Not here:** building scores and MusicXML, and making a new performance from the lesson and
  shape files (`lessons_render.py`). Use the Python scripts for those.

## The files

| File | What it holds |
|---|---|
| `cmd/mozart/main.go` | The commands and their options |
| `cmd/mozart/notes.go` | Reading the notes: the bar notation, repeats, tied notes |
| `cmd/mozart/notes.json` | The notes, copied from `scripts/k265/k265_data.py` by `export_notes.py` |
| `cmd/mozart/perform.go` | The performer: timing, loudness, note lengths, trills, pedal |
| `cmd/mozart/midi.go` | Writing the MIDI file |
| `cmd/mozart/audio.go` | FluidSynth, tone, the hall reverb, level, ffmpeg |
| `cmd/mozart/perform_test.go` | The check against the Python scripts |

## Tied notes

A tied note is joined to the note it is tied to, in the same voice first (`joinTies` in `notes.go`,
and `join_ties` in `scripts/k265/k265_build.py`; the two do the same and should be changed together).
Until 20 Dec 2026 the Python scripts used a library routine that mixed up the voices of a hand, and
Variations II, IV, VIII and IX were published with some notes held too long and others missing.
Both programs now join them correctly, and those four pieces were played again.
