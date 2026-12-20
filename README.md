# Playing Mozart with Claude

Mozart's Twelve Variations on "Ah, vous dirai-je, Maman", K. 265, transcribed from the score and played by an AI model (Claude) under the direction of an amateur pianist. This repository holds the scores, the audio, the performed MIDI, and the scripts that made them.

The site, once published: <https://kennygrant.github.io/mozart/>. It tells the story with examples you can listen to, from the first flat render to the final version.

![The first page of Mozart's manuscript of the variations](notes/images/mozart_manuscript_page1.jpg)

*The first page of Mozart's manuscript: the theme and Variations I to III.*

## What is in the repository

| Path | What it holds |
|---|---|
| `index.html` | The home page: the story, with examples |
| `variations.html` | The theme and all twelve variations, to play and download |
| `music/k265/audio/` | The 13 finished recordings (MP3) |
| `music/k265/scores/` | A score for each piece and the full score (PDF) |
| `music/k265/midi/` | The performed MIDI of each recording: every note with its exact time, length and loudness |
| `music/k265/midi/settings/` | The settings each performance was made from (JSON) |
| `music/k265/xml/` | The transcription, as MusicXML |
| `music/k265/examples/` | Earlier versions of Variation I used on the home page, named after the version they come from |
| `music/k265/recordings/` | Two pianists' recordings of the set, Stefano Ligoratti and Simone Renzi (CC BY 3.0, from IMSLP), and Variation XI cut from each |
| `music/k265/sources/` | An old Paris print of the variations (Porro) and Mozart's manuscript |
| `site/` | The pages' styles, scripts, fonts and pictures |
| `scripts/` | Scripts for the site: waveforms, the score excerpt, the opening clip, and fetching the piano |
| `scripts/k265/` | The scripts that play the music |
| `notes/images/` | Pictures used in this README |

## How to play it

You need Python 3 and two programs, [FluidSynth](https://www.fluidsynth.org) and [ffmpeg](https://ffmpeg.org). On a Mac with [Homebrew](https://brew.sh):

```bash
brew install fluidsynth ffmpeg
```

Then, once, from the top of the repository:

```bash
python3 -m venv .venv              # a private Python folder for this repository's packages
source .venv/bin/activate
pip install -r requirements.txt
sh scripts/get_soundfont.sh        # fetches the piano (32 MB) into soundfonts/
```

In a new terminal window, run `source .venv/bin/activate` again before using the scripts. Without it you will see `ModuleNotFoundError: No module named 'numpy'`. Git ignores `.venv/`.

Run the commands below from the top of the repository. The paths you give them are relative to `music/k265`. New files go under `music/k265/out/`, which git ignores. **Nothing is ever overwritten:** a command stops if the file it would write already exists, so pick a new name or delete the old file.

**Play a piece again exactly as published**, from its settings:

```bash
python3 scripts/k265/replay.py midi/settings/k265_thema.json --out out/k265_thema.mp3
```

This writes `out/k265_thema.mp3` and the MIDI beside it. For the Thema the MIDI comes out identical, byte for byte, to `midi/k265_thema.mid`. (Only the Thema was checked this way after the scripts were moved into this repository.)

**Build a piece from the notes:** the score PDF, the MusicXML, and a plain performance (MP3 and MIDI) with none of the shaping:

```bash
python3 scripts/k265/k265_build.py thema
```

This writes `k265_thema.pdf`, `.musicxml`, `.mp3` and `.mid` into `music/k265/out/` (add `--out out/try` for another folder). The published `scores/` and `xml/` are never written to. Tested on the Thema: the built score has the same notes as the published one, but lacks a few marks that the published MusicXML has (the slurs in bar 16, and the fermatas over the barlines of bars 8 and 24), so the published MusicXML is the better copy. To engrave a PDF from the published MusicXML instead, add `--pdf-from-xml`.

**Render an existing MIDI with a different room sound:**

```bash
python3 scripts/k265/rerender.py midi/k265_thema.mid --out out/k265_thema_hall.mp3 --hall hall
```

The reverbs are `hall`, `concert`, `concert_big` (used for most pieces) and `concert_wet`.

**Make a new performance** by shaping a piece with a shape file:

```bash
python3 scripts/k265/lessons_render.py var1 --music out/try --shape var1_shape.json
```

This plays Variation I with the general rules in `scripts/k265/ligoratti_lessons.json` plus the shaping in `scripts/k265/var1_shape.json`, and writes the MP3, the MIDI and a settings file under `out/try/`.

### How the notes, the settings and the MIDI fit together

- **The notes** live in one file, `scripts/k265/k265_data.py`. The MusicXML and the score PDFs are built from it. (The published MusicXML carries a few marks added later; see the build command above.) They say what to play, with nothing about how.
- **A settings file** (JSON, in `music/k265/midi/settings/`) is the recipe for one performance: the tempo, the time of every beat, how much louder or softer each bar is, the balance between the hands, and which reverb to use.
- **The MIDI** is the result of applying the recipe to the notes. It holds every note with its exact start time, length and loudness, plus the pedal.

So the MIDI is the final reference for the playing, and an MP3 can be made from the MIDI alone (`rerender.py`). The one thing the MIDI does not carry is the sound: which piano, and which reverb (the `reverb` line in the settings file).

The settings files exist because a MIDI is hard to edit by hand, while "bar 15 louder, slow into the cadence" is a one-line change in the recipe.

### Settings files and shape files

A **shape file** is the instructions for one piece, written by hand. `var1_shape.json` says, for each section and each time through it: how loud each hand is (as a change from the normal level, which can ramp from one value to another), and how long the notes are held (`art`: 0.5 is a clear staccato, about 1 is legato). For example, its first entry makes the first section a little staccato the first time; the second makes the repeat softer and more legato; another makes the left hand swell through the second section.

A **settings file** is the full recipe a performance was made from: the tempo, the time of every beat, the loudness change for every bar, and the shape. A settings file plus the notes in `scripts/k265/k265_data.py` gives the MIDI again. To change a performance, copy its settings file or shape file, edit the copy, and render it under `out/`.

## How the transcription was made, and what went wrong

The notes were read bar by bar from the pages of the Neue Mozart-Ausgabe (the modern scholarly edition; [free to read online](https://dme.mozarteum.at/DME/nma/start.php?l=2), not included here) and typed into a compact notation in `scripts/k265/k265_data.py`. A script turns that into the MusicXML, the scores and the performances.

To read where a note sits, Claude drew a grid over an enlargement of the page: a line for every pitch, with C in red. Here is the same method on a bar of Mozart's manuscript:

![A bar of the manuscript with a coloured line for each pitch and boxes round three notes](site/checks/var4_manuscript.jpg)

A second tool finds note heads and names their pitch. It misses half notes and grace notes, and near the edge of a page it can be one step out, so everything it found was checked against the grid.

The transcription was then checked against a second source, an old Paris print (Porro). The print is above and our engraving below:

![The theme in the Paris print](site/checks/thema_porro.jpg)
![The theme in our transcription](site/checks/thema_ours.png)

*The Thema: all 24 bars compared, no errors found. The print has no trill in bar 7.*

![The opening of Variation I in the Paris print](notes/images/var1_porro.jpg)
![The opening of Variation I in our transcription](notes/images/var1_ours.png)

*Variation I: these pictures were made, but the bar-by-bar comparison was never done.*

![Variation IV, bars 9 to 12, in the Paris print](site/checks/var4_porro.jpg)
![Variation IV, bars 9 to 12, in our transcription](site/checks/var4_ours.png)

*Variation IV: in the second bar shown, the print has F natural in the left hand. Mozart's manuscript has F sharp, and so do we.*

### Known problems

- **Only the Thema was fully checked against the print.** Variations II to XII were never compared with it.
- **Variation XI, bar 10:** the sighing figures do not add up to a full bar as printed. They are written here with dotted values so that they do.
- **Variation XI, bar 16:** a group of six fast notes is engraved with a single "3" over it.
- **Markings left out of the scores:** most slurs, staccato dots, accents and the "m.s." (left hand) marks are not engraved. The two slurs in bar 16 of the Thema are in the score, but a rebuild from the note data would drop them.
- **Two false starts.** The very first Thema was written from memory and had wrong notes; it was replaced. An arrangement for two guitars was once used as a source by mistake; that was rejected, and only the score for piano has been used since.
- **Claude cannot hear.** Every judgement about the sound was made by measuring the MIDI or the audio, or by the person listening.

## Sources, credits and licences

- **Code:** MIT (see `LICENSE`).
- **Music, scores and text:** CC BY 4.0. Its full text follows the MIT licence in `LICENSE`.
- **The pianists' recordings** in `music/k265/recordings/`: Stefano Ligoratti (IMSLP #72959) and Simone Renzi (IMSLP #300157), both tagged [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/) there. They are not covered by this repository's licences. The two whole recordings are unchanged; the two `_var11` files were cut from them.
- **The Paris print** (Porro, Paris, no date, plate 79; dated between 1786 and 1796 in the Library of Congress’s catalogue): from IMSLP (#104399), where it is tagged public domain. The copy scanned appears to be Harvard Library's; it is listed in the [Music Treasures Consortium](https://www.loc.gov/item/consortium.hvd_011433003/) hosted by the Library of Congress, which makes items freely available for scholarly use and says other uses may need permission from, or credit to, the holding library. [Harvard Library](https://library.harvard.edu/policy-access-digital-reproductions-works-public-domain) claims no copyright in its openly available scans of public-domain works.
- **Mozart's manuscript:** from IMSLP (#472376), where it is tagged public domain. The copy here is that scan with the paper cleaned and lightened; nothing else was changed.
- **Piano:** [GeneralUser GS](https://www.schristiancollins.com/generaluser) by S. Christian Collins. The first example on the home page (`k265_var1_v1.mp3`) used a different piano, FluidR3 by Frank Wen, released under the MIT licence.
- **Fonts:** Cormorant Garamond and EB Garamond, both under the SIL Open Font License (texts in `site/fonts/`).
