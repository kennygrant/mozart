# For AI agents

You have been asked to play or change this music. Read the section "How to play it" in `README.md` first; it has the setup and three commands that work.

- **Never overwrite the published files** in `music/k265/audio/`, `midi/`, `scores/` or `xml/`. The scripts refuse to, and so should you.
- **Write new work under `music/k265/out/`**, in a folder of its own (for example `out/slower/`). Git ignores that folder.
- **Change a performance through its instructions, not its MIDI.** Copy a player file (`players/`), a shape (`music/k265/shapes/`) or a settings file (`music/k265/midi/settings/`), edit the copy, and play it with `scripts/k265/play.py` (or `mozart` in `go/`). Do not edit MIDI by hand.
- **The notes live in `scripts/k265/k265_data.py`.** Do not change them unless you were asked to correct the transcription, and then check the bar against a source in `music/k265/sources/`.
- **Try one piece first** and listen to it, or have the person listen, before rendering all thirteen.
- **Paths:** `play.py` takes them as seen from where you run it; `k265_build.py` and `rerender.py` take them relative to `music/k265`.
- **Say what you could not check.** If you cannot hear the result, say so, and back any claim about the sound with a measurement of the MIDI or the audio.
- Loudness is in MIDI velocity (0 to 127); about 3.5 is one decibel. Note length (`art`) is a share of the written length: 0.5 is staccato, about 1 is legato.
- Keep phrases whole: start and end a change of loudness, speed or touch at the start or end of a section, not in the middle of one.
