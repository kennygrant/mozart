# mozart: the playing, as one Go program

`mozart` plays piano music from a MusicXML file, shaped by a settings file, and writes the
performance as MIDI and MP3. The Thema and the twelve variations in this repository can be played by
their short names (`thema`, `var1` … `var12`). It is a Go version of the playing scripts
in `scripts/k265`. The Python scripts are unchanged; they still build the scores and the
MusicXML.

## Install

You need [Go](https://go.dev/dl/) (1.21 or later) and two other programs, FluidSynth and ffmpeg:

```bash
brew install fluidsynth ffmpeg       # on a Mac
cd go
go build -o bin/mozart ./cmd/mozart  # makes the program go/bin/mozart
bin/mozart soundfont                   # fetches the piano sound (32 MB), once
```

`go install ./cmd/mozart` (run in `go/`) puts it in `~/go/bin` instead, so that plain `mozart` works
if that folder is on your PATH. Either way, run it from anywhere inside the repository: it finds
`music/k265` by looking upwards.

## Use

```bash
bin/mozart play piece.musicxml --player ../players/mozart.json    # a MusicXML file, played by the Mozart player
bin/mozart play piece.musicxml --player ../players/mozart.json --settings piece.json    # ... with this piece's own settings
bin/mozart play piece.musicxml                    # no player and no settings: played plainly
bin/mozart play ../music/k265/xml/k265_thema.musicxml --player ../players/mozart.json    # one to try: the Thema from its MusicXML
bin/mozart play examples/greensleeves/greensleeves.musicxml --player ../players/mozart.json    # or a piece from outside the repository
bin/mozart play thema                             # one of this repository's pieces (K. 265), with its published settings
bin/mozart play var5 --tempo 0.9                  # a tenth slower
bin/mozart play var11 --lh -5 --hall concert      # left hand softer, a smaller room
bin/mozart play all                               # all thirteen
bin/mozart list                                   # this repository's pieces: thema, var1 ... var12
bin/mozart render ../music/k265/midi/k265_thema.mid --hall hall    # any MIDI file, same piano
```

`examples/greensleeves/` holds a finished example: the score, the performance as MP3 and MIDI,
and the record of what was played.

`play` writes three files: the MP3, the MIDI, and the settings it used (`name.played.json`).
Run inside this repository they go to `music/k265/out/` (ignored by git); elsewhere, to the folder
you are in. Nothing is replaced unless you add `--overwrite`.

| Option | What it does |
|---|---|
| `--tempo 0.9` | Slower (below 1) or faster (above 1) |
| `--lh -5`, `--rh 4` | That hand softer (-) or louder (+); 3.5 is about 1 dB |
| `--hall concert` | The room: `hall`, `concert`, `concert_big` (the usual one) or `concert_wet` |
| `--seed 3` | Different small random variations |
| `--player FILE` | The player file: the general way of playing |
| `--settings FILE` | The piece's settings file |
| `--midi` | Write only the MIDI (FluidSynth and ffmpeg are not needed) |
| `--out FILE` | The MP3 to write |
| `--overwrite` | Replace files that exist |

## The three files

| File | What it holds | Who writes it |
|---|---|---|
| `piece.musicxml` | The notes as written | A notation program, or the Python scripts here |
| A player file (`--player`) | The general way of playing, for any piece: tempo habits, phrase shaping, balance of the hands, touch, the room | You, or an AI model asked to; `../players/mozart.json` is one |
| `piece.json` (`--settings`) | The choices made for this one piece: its tempo, sections or particular bars louder or softer, staccato or legato passages, pedal, which trills | The same |

The layers, last word last: the built-in defaults, the player file, the piece's settings, the
options on the command line. Out come `piece.mp3`, `piece.mid` and `piece.played.json`, which is a
complete settings file of exactly what was played.

- **Which settings.** `--settings FILE` if given; else a file with the same name ending `.json`
  beside the score (`piece.musicxml` and `piece.json`); else none.
- **With neither a player nor settings** the piece is played plainly: a steady tempo with a
  little give at the phrase ends, repeats a little softer, every trill.

### A player file

A player file is a list of rules, all optional. `players/mozart.json` (at the top of the repository) has every one, with a note
beside each; copy it to make another player. The same rules can be written in the `"style"` part
of a piece's settings file, where they override the player for that piece.

| Rules | What they do |
|---|---|
| `tempo_factor`, `phrase_bars`, `mid_phrase_push`, `slow_bars_in_phrase`, `first_bar`, `penultimate_bar`, `ritardando`, `final_stretch` | Timing: from these the program works out the moment of every beat |
| `bar_vel_in_phrase`, `echo`, `lh_vel` | Loudness: by place in the phrase, on repeats, between the hands |
| `melody_vel`, `accompaniment_vel`, `phrase_swell`, `beat_accent` | The basic loudness of each hand, the rise and fall of a phrase, accents on the beat |
| `touch` | How long keys are held: lower is more detached |
| `timing_jitter`, `vel_jitter`, `melody_lead` | The small human unevenness |
| `trills`, `ornaments`, `score_staccato`, `reverb`, `seed` | Trills, mordents and turns, staccato dots, the room, the random variations |

`players/ligoratti.json`, the rules the published performances started from, is a player file
too. It names bars of K. 265 by number (`slow_bars`, `bar_vel`); `mozart.json` says
the same by place in the phrase, so it fits other pieces.

### A piece's settings file

These are the files the Python scripts write (`music/k265/midi/settings/`), and all of them still
work. Every field is optional; they are listed at the top of `cmd/mozart/perform.go`. What a
settings file gives outright wins over the player's rules: if it has `beat_times` (the moment of
every beat) the player's timing rules are not used, and likewise `bar_vel` for loudness. The
published K. 265 settings have both, so a player file changes only their touch. A settings file
written for use with a player would leave those two out and hold only the piece's own choices:
`tempo_bpm`, `rh_bar_vel` and `lh_bar_vel` (added on top of the player's loudness), `art_bars`,
`staccato_bars`, `trill_bars`, `pedal_bars`, `fermata_holds`, `play_repeats`, `reverb`, and
`score_staccato: false` to pass over the staccato dots in the score. Or, easier to write, a `shape`
(next).

### Shapes: sections and passes

A piece's settings file can shape it by sections and passes instead of bar by bar. This is the
format the Python scripts use too; the Thema's and Variation I's published settings keep the shape
they were made with under `"shape"`, and `music/k265/shapes/` holds those two shapes on their own.

```json
{
  "shape": {
    "passes": [
      {"section": 1, "pass": 1, "vel": {"rh": [-14, 2], "lh": [-8, 2]}, "trills": false},
      {"section": 1, "pass": 2, "staccato": ["rh", "lh"], "trills": true},
      {"section": 2, "pass": "all", "bars": [9, 12], "vel": {"rh": [-6, 0], "lh": [-12, -2]}},
      {"section": 2, "pass": 2, "art": {"rh": 0.6}}
    ],
    "rules_override": {"ritardando": {"bars": 3, "to": 1.2}},
    "last_bar_art": 1.05
  }
}
```

- **Which bars a rule covers:** `section` (the repeated sections, counted from 1; leave it out for
  the whole piece), `pass` (1 the first time, 2 the repeat, `"all"`), and `bars` or `form_bars`
  (`[first, last]` by bar number, counted as a listener counts them: an upbeat is not counted, and a
  second ending has the number of the first).
- **What it does:** `vel` per hand, `[at the start, at the end]`, spread evenly over the bars;
  `staccato` (hands); `art` per hand (how long keys are held, as a share of the written length);
  `trills` (true or false).
- **Single values:** `rules_override` changes the player's rules for this piece; `staccato_art`,
  `last_bar_art`, `vel_floor`.
- A shape is used only when the settings file has no `rh_bar_vel` or `lh_bar_vel` of its own (the
  published ones have both, made from their shape).

### What is read from a MusicXML file

- **Read:** notes, chords, rests, the voices of each hand, ties, grace notes, trills, mordents,
  turns, staccato dots, dynamic marks, repeats with first and second endings, an upbeat, changes
  of time signature, tempo marks (changes too), and the jumps da capo, dal segno, Fine, to coda and
  coda. The hands are two parts (the first is the right hand) or one part on two staves. Plain
  (`.musicxml`, `.xml`) or compressed (`.mxl`).
- **After a jump** (D.C. or D.S.) the music is played without its repeats, to the Fine, or to the
  "to coda" mark and on from the coda.
- **Not handled yet:** gradual tempo changes written as words (rit., accel.), fermatas and pedal
  marks in the score (they come from a settings file), long trills, arpeggiated chords, more than
  one instrument.
- **Tried on:** this repository's 13 files, small test scores, and four files from other sources:
  Greensleeves (MuseScore 3.5), Für Elise (3/8 with an upbeat, repeats and endings, tempo changes),
  Clair de Lune (9/8, many tempo changes) and Mozart's Sonata No. 16, first movement. All four play,
  with every written note accounted for. Clair de Lune's rolled chords are struck together.
- **This repository's 13 files have no tempo marks;** their tempos are kept in the program
  (`k265Tempo` in `musicxml.go`), from `scripts/k265/k265_data.py`.

## How close it is to the Python scripts and the published files

- **The playing.** With the small random variations switched off in both, this program (reading
  the published MusicXML) and the Python scripts give the same performance for all 13 pieces: the same keys at the same moments
  with the same loudness. `go test ./...` checks this. In normal use the random variations
  (a few milliseconds, a few steps of loudness, the number of turns in a trill) come from Go's
  random numbers, so a performance is close to the published one but not identical.
- **The staccato dots.** The published MusicXML has staccato dots that the notes the performances
  were made from did not (Variations III, IV, VII, VIII and IX). Played as written, 34 notes of
  Variation III and 24 of Variation IV come out shorter than published; in the other three the
  settings already decide the note lengths. Add `"score_staccato": false` to a settings file to get
  the published playing exactly (the comparison above does this).
- **The sound.** The published MIDI rendered by this program has the same length and level as
  the published MP3 (within about 1 dB), with the same piano. The hall is made from random noise,
  so it is not sample for sample the same.
- **The player's rules.** Planned again from the rules stored in their settings files, the
  Thema and Variations I and II get exactly their published beat times and bar loudness (the other
  ten were retimed by hand or from a recording afterwards). `go test` checks this.
- **Shapes.** From the MusicXML alone, with `players/ligoratti.json` as the player and
  a settings file holding only their shape, the Thema and Variation I come out byte for byte as
  published.
- **Not here:** building scores and MusicXML. Use the Python scripts for those.

## The files

| File | What it holds |
|---|---|
| `cmd/mozart/main.go` | The commands and their options |
| `cmd/mozart/notes.go` | The notes: bars, voices, repeats and jumps, tied notes |
| `cmd/mozart/musicxml.go` | Reading the notes from a MusicXML file |
| `cmd/mozart/perform.go` | The performer: timing, loudness, note lengths, trills, pedal |
| `cmd/mozart/player.go` | The player's rules turned into beat times and bar loudness for a piece |
| `cmd/mozart/shape.go` | Shapes: sections and passes turned into bar-by-bar settings |
| `../players/` | The player files, shared with the Python scripts: `mozart.json`, `ligoratti.json` |
| `examples/greensleeves/` | An example: a MuseScore file played with the Mozart player, and everything it produced |
| `cmd/mozart/midi.go` | Writing the MIDI file |
| `cmd/mozart/audio.go` | FluidSynth, tone, the hall reverb, level, ffmpeg |
| `cmd/mozart/*_test.go` | The checks: against the Python scripts and the published settings, and small scores with the other things a MusicXML file can hold |

## Tied notes

A tied note is joined to the note it is tied to, in the same voice first (`joinTies` in `notes.go`,
and `join_ties` in `scripts/k265/k265_build.py`; for K. 265 the two give the same and should be
changed together). The Go version works pitch by pitch, so a tie can lead into one note of a chord.
Until 20 Dec 2026 the Python scripts used a library routine that mixed up the voices of a hand, and
Variations II, IV, VIII and IX were published with some notes held too long and others missing.
Both programs now join them correctly, and those four pieces were played again.
