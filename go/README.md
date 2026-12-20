# mozart: the playing, as one Go program

`mozart` plays piano music from a MusicXML file, shaped by a settings file, and writes the
performance as MIDI and MP3. The Thema and the twelve variations are built in. It is a Go version of the playing scripts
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
bin/mozart play piece.musicxml --player players/mozart.json    # a MusicXML file, played by the Mozart player
bin/mozart play piece.musicxml --player players/mozart.json --settings piece.json    # ... with this piece's own settings
bin/mozart play piece.musicxml                    # no player and no settings: played plainly
bin/mozart play ../music/k265/xml/k265_thema.musicxml --player players/mozart.json    # one to try: the Thema from its MusicXML
bin/mozart play thema                             # a built-in piece (K. 265), as published
bin/mozart play var5 --tempo 0.9                  # a tenth slower
bin/mozart play var11 --lh -5 --hall concert      # left hand softer, a smaller room
bin/mozart play all                               # every built-in piece
bin/mozart list                                   # the built-in pieces: thema, var1 ... var12
bin/mozart render ../music/k265/midi/k265_thema.mid --hall hall    # any MIDI file, same piano
```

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
| A player file (`--player`) | The general way of playing, for any piece: tempo habits, phrase shaping, balance of the hands, touch, the room | You, or an AI model asked to; `players/mozart.json` is one |
| `piece.json` (`--settings`) | The choices made for this one piece: its tempo, particular bars louder or softer, staccato or legato passages, pedal, which trills | The same |

The layers, last word last: the built-in defaults, the player file, the piece's settings, the
options on the command line. Out come `piece.mp3`, `piece.mid` and `piece.played.json`, which is a
complete settings file of exactly what was played.

- **Which settings.** `--settings FILE` if given; else a file with the same name ending `.json`
  beside the score (`piece.musicxml` and `piece.json`); else none.
- **With neither a player nor settings** the piece is played plainly: a steady tempo with a
  little give at the phrase ends, repeats a little softer, every trill.

### A player file

A player file is a list of rules, all optional. `players/mozart.json` has every one, with a note
beside each; copy it to make another player. The same rules can be written in the `"style"` part
of a piece's settings file, where they override the player for that piece.

| Rules | What they do |
|---|---|
| `tempo_factor`, `phrase_bars`, `mid_phrase_push`, `slow_bars_in_phrase`, `first_bar`, `penultimate_bar`, `ritardando`, `final_stretch` | Timing: from these the program works out the moment of every beat |
| `bar_vel_in_phrase`, `echo`, `lh_vel` | Loudness: by place in the phrase, on repeats, between the hands |
| `melody_vel`, `accompaniment_vel`, `phrase_swell`, `beat_accent` | The basic loudness of each hand, the rise and fall of a phrase, accents on the beat |
| `touch` | How long keys are held: lower is more detached |
| `timing_jitter`, `vel_jitter`, `melody_lead` | The small human unevenness |
| `trills`, `score_staccato`, `reverb`, `seed` | Ornaments, staccato dots, the room, the random variations |

`scripts/k265/ligoratti_lessons.json`, the rules the published performances started from, is a
player file too. It names bars of K. 265 by number (`slow_bars`, `bar_vel`); `mozart.json` says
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
`score_staccato: false` to pass over the staccato dots in the score.

### What is read from a MusicXML file

- **Read:** notes, chords, rests, the voices of each hand, ties, grace notes, trills, staccato
  dots, dynamic marks, repeats with first and second endings, the time and key signatures, a tempo
  mark. The hands are two parts (the first is the right hand) or one part on two staves. It must
  be uncompressed (`.musicxml` or `.xml`, not `.mxl`).
- **Not handled yet:** an upbeat (a short first bar), changes of time signature or tempo inside
  the piece, da capo and coda jumps, ornaments other than trills and grace notes, more than one
  instrument. Files from other notation programs have not been tried; the 13 in `music/k265/xml`
  have.

## How close it is to the Python scripts and the published files

- **The playing.** With the small random variations switched off in both, this program and the
  Python scripts give the same performance for all 13 pieces: the same keys at the same moments
  with the same loudness. `go test ./...` checks this. In normal use the random variations
  (a few milliseconds, a few steps of loudness, the number of turns in a trill) come from Go's
  random numbers, so a performance is close to the published one but not identical.
- **From MusicXML.** The 13 published MusicXML files, played with the published settings, give
  the same performance as the built-in notes (`go test` checks this too), with one exception:
  the MusicXML has staccato dots that the built-in notes do not (Variations III, IV, VII, VIII
  and IX). Played from the MusicXML, 34 notes of Variation III and 24 of Variation IV come out
  shorter than published; in the other three the settings already decide the note lengths. Add
  `"score_staccato": false` to a settings file to get the published playing exactly.
- **The sound.** The published MIDI rendered by this program has the same length and level as
  the published MP3 (within about 1 dB), with the same piano. The hall is made from random noise,
  so it is not sample for sample the same.
- **The player's rules.** Planned again from the rules stored in their settings files, the
  Thema and Variations I and II get exactly their published beat times and bar loudness (the other
  ten were retimed by hand or from a recording afterwards). `go test` checks this.
- **Not here:** building scores and MusicXML, and the shape files of `lessons_render.py` (which say
  "this pass of this section, louder"). Use the Python scripts for those.

## The files

| File | What it holds |
|---|---|
| `cmd/mozart/main.go` | The commands and their options |
| `cmd/mozart/notes.go` | The notes: bars, voices, repeats, tied notes; the built-in pieces' bar notation |
| `cmd/mozart/musicxml.go` | Reading the notes from a MusicXML file |
| `cmd/mozart/notes.json` | The notes, copied from `scripts/k265/k265_data.py` by `export_notes.py` |
| `cmd/mozart/perform.go` | The performer: timing, loudness, note lengths, trills, pedal |
| `cmd/mozart/player.go` | The player's rules turned into beat times and bar loudness for a piece |
| `players/mozart.json` | A player file |
| `cmd/mozart/midi.go` | Writing the MIDI file |
| `cmd/mozart/audio.go` | FluidSynth, tone, the hall reverb, level, ffmpeg |
| `cmd/mozart/perform_test.go` | The check against the Python scripts |
| `cmd/mozart/musicxml_test.go` | The check that the published MusicXML plays like the built-in notes |

## Tied notes

A tied note is joined to the note it is tied to, in the same voice first (`joinTies` in `notes.go`,
and `join_ties` in `scripts/k265/k265_build.py`; for the built-in notes the two do the same and should
be changed together). The Go version works pitch by pitch, so a tie can lead into one note of a chord.
Until 20 Dec 2026 the Python scripts used a library routine that mixed up the voices of a hand, and
Variations II, IV, VIII and IX were published with some notes held too long and others missing.
Both programs now join them correctly, and those four pieces were played again.
