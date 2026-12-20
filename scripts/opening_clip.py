#!/usr/bin/env python3
"""Make the short clip that plays softly when the home page opens.

    python3 scripts/opening_clip.py

The home page shows the first four bars of Variation I and lets the notes
appear one at a time. This script
  1. reads the performed MIDI of the final Variation I and notes the moment
     each of those notes is played, so the page can show each note exactly
     when it sounds, and
  2. cuts the same four bars from the final MP3, fading out over the last bar.

It writes music/k265/examples/k265_var1_v10_opening.mp3 and site/opening.js.
Needs ffmpeg and the Python package "mido".
"""
import json
import os
import subprocess

import mido

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MIDI = os.path.join(ROOT, "music", "k265", "midi", "k265_var1.mid")
MP3 = os.path.join(ROOT, "music", "k265", "audio", "k265_var1.mp3")
CLIP = "music/k265/examples/k265_var1_v10_opening.mp3"     # as the page links to it
OUT = os.path.join(ROOT, "site", "opening.js")

STEPS = 4 * 8        # four bars of 2/4 in sixteenth notes: 32 moments at which notes appear
FADE_FROM = 3 * 8    # start fading at the beginning of bar 4 ...
TAIL = 0.5           # ... and reach silence this many seconds after bar 4 ends


def onsets():
    """The moments (seconds) at which notes start, the two hands merged."""
    t, times = 0.0, []
    for msg in mido.MidiFile(MIDI):
        t += msg.time
        if msg.type == "note_on" and msg.velocity > 0:
            if not times or t - times[-1] > 0.025:      # notes within 25 ms are played together
                times.append(t)
    return times


def main():
    times = onsets()
    end = times[STEPS] + TAIL                 # times[STEPS] is the first note of bar 5
    fade_from = times[FADE_FROM]
    os.makedirs(os.path.dirname(os.path.join(ROOT, CLIP)), exist_ok=True)
    subprocess.run(
        ["ffmpeg", "-v", "error", "-y", "-i", MP3, "-t", f"{end:.3f}",
         "-af", f"afade=t=out:st={fade_from:.3f}:d={end - fade_from:.3f}",
         "-codec:a", "libmp3lame", "-b:a", "128k", os.path.join(ROOT, CLIP)], check=True)

    data = {"src": CLIP, "times": [round(x, 3) for x in times[:STEPS]]}
    with open(OUT, "w") as f:
        f.write("// Made by scripts/opening_clip.py. Do not edit by hand.\n")
        f.write("// times: when each of the excerpt's notes is played in the clip, in seconds.\n")
        f.write("window.OPENING = " + json.dumps(data, separators=(",", ":")) + ";\n")
    print(f"wrote {CLIP} ({end:.2f} s, fading from {fade_from:.2f} s) and site/opening.js ({STEPS} note times)")


if __name__ == "__main__":
    main()
