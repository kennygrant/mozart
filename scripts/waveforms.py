#!/usr/bin/env python3
"""Measure the loudness shape of every piece and write site/waveforms.js.

    python3 scripts/waveforms.py

For each MP3 in music/k265/audio/ the audio is cut into BARS equal slices of
time, and the loudness (RMS level) of each slice becomes one bar of the little
waveform on the home page. All pieces share ONE scale: 99 is the loudest slice
anywhere in the set, so a quiet piece really does look quieter than a loud one.

Needs ffmpeg (to decode the MP3s) and numpy. Run it again whenever an audio
file changes; the page reads the result from site/waveforms.js.
"""
import json
import os
import subprocess

import numpy as np

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
AUDIO = os.path.join(ROOT, "music", "k265", "audio")
OUT = os.path.join(ROOT, "site", "waveforms.js")
BARS = 110          # bars per piece
RATE = 8000         # samples per second used for measuring (plenty for loudness)

# The pieces in playing order: file name without ".mp3".
PIECES = ["k265_thema"] + [f"k265_var{i}" for i in range(1, 13)]

# Other recordings shown on the site, measured on the same scale as the set
# (anything louder than the set's loudest moment is drawn at full height).
# Name used by the page -> path of the MP3 under music/k265/.
OTHERS = {"k265_var1_v1": "examples/k265_var1_v1.mp3",
          "k265_var1_v3": "examples/k265_var1_v3.mp3",
          "k265_var1_v4": "examples/k265_var1_v4.mp3",
          "k265_var1_v8": "examples/k265_var1_v8.mp3",
          # Two pianists' recordings (CC BY 3.0, from IMSLP): the whole set, and Variation XI cut from it.
          "ligoratti_k265": "recordings/ligoratti_k265.mp3",
          "renzi_k265": "recordings/renzi_k265.mp3",
          "ligoratti_k265_var11": "recordings/ligoratti_k265_var11.mp3",
          "renzi_k265_var11": "recordings/renzi_k265_var11.mp3"}


def samples(path):
    """The MP3 as mono samples between -1 and 1."""
    raw = subprocess.run(
        ["ffmpeg", "-v", "error", "-i", path, "-ac", "1", "-ar", str(RATE), "-f", "s16le", "-"],
        check=True, capture_output=True).stdout
    return np.frombuffer(raw, np.int16).astype(np.float32) / 32768


# The pianists' recordings were made at a lower level than ours, so on our scale
# they would be drawn almost flat. Each pianist's files are therefore raised by one
# gain, chosen so that his whole recording is as loud on average as our whole set.
# File -> the whole recording that sets its gain.
LEVEL_WITH = {"ligoratti_k265": "ligoratti_k265", "ligoratti_k265_var11": "ligoratti_k265",
              "renzi_k265": "renzi_k265", "renzi_k265_var11": "renzi_k265"}


def measure(path):
    """Loudness of each of BARS equal slices, the length in seconds, and the sum of squares and sample count."""
    x = samples(path)
    per_bar = len(x) // BARS
    return (np.sqrt((x[:per_bar * BARS].reshape(BARS, per_bar) ** 2).mean(axis=1)), round(len(x) / RATE, 1),
            (float((x.astype(np.float64) ** 2).sum()), len(x)))


def main():
    levels, seconds = {}, {}
    power = {}
    for name in PIECES:
        levels[name], seconds[name], power[name] = measure(os.path.join(AUDIO, name + ".mp3"))
    loudest = max(levels[name].max() for name in PIECES)   # the shared scale comes from the set
    for name, path in OTHERS.items():
        levels[name], seconds[name], power[name] = measure(os.path.join(os.path.dirname(AUDIO), path))

    def average(names):                                    # average loudness (RMS) of several files together
        return (sum(power[n][0] for n in names) / sum(power[n][1] for n in names)) ** 0.5
    for name, whole in LEVEL_WITH.items():
        levels[name] = levels[name] * (average(PIECES) / average([whole]))

    data = {name: {"seconds": seconds[name],
                   "bars": [min(99, int(v)) for v in np.round(99 * levels[name] / loudest)]}
            for name in list(PIECES) + list(OTHERS)}

    with open(OUT, "w") as f:
        f.write("// Made by scripts/waveforms.py from the MP3s. Do not edit by hand.\n")
        f.write("// bars: loudness of each of %d equal slices of the piece, 0-99, one scale for all pieces.\n" % BARS)
        f.write("window.WAVEFORMS = " + json.dumps(data, separators=(",", ":")) + ";\n")

    total = sum(seconds[name] for name in PIECES)
    print(f"wrote {os.path.relpath(OUT, ROOT)}: {len(PIECES)} pieces, {int(total // 60)} min {int(round(total % 60))} s")
    for name in list(PIECES) + list(OTHERS):
        print(f"  {name:16s} {seconds[name]:6.1f} s   loudest bar {max(data[name]['bars']):2d}")


if __name__ == "__main__":
    main()
