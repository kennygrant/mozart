#!/usr/bin/env python3
"""Engrave the opening of Variation I and put it into the home page.

    python3 scripts/score_excerpt.py

Reads the MusicXML, engraves its first four bars with Verovio as an SVG drawing, and
writes it into index.html between the two "excerpt" comment lines. The drawing
is placed in the page itself (not a separate file) so that the page's style can
make the staff lines faint and its script can show the notes one at a time.

Needs the Python package "verovio" (pip install verovio).
"""
import os
import re

import verovio

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SOURCE = os.path.join(ROOT, "music", "k265", "xml", "k265_var1.musicxml")
PAGE = os.path.join(ROOT, "index.html")
BARS = "1-4"
START, END = "<!-- excerpt:start -->", "<!-- excerpt:end -->"


def engrave():
    tk = verovio.toolkit()
    tk.setOptions({
        "pageWidth": 1500,            # the four bars fit on one line
        "pageHeight": 3000,
        "adjustPageHeight": True,     # no empty space under the music
        "scale": 40,
        "minLastJustification": 0,    # stretch the line to the full width
        "pageMarginLeft": 0, "pageMarginRight": 0, "pageMarginTop": 20, "pageMarginBottom": 0,
        "header": "none", "footer": "none",
        "svgViewBox": True,           # the drawing scales to the width of the page
        "xmlIdSeed": 1,               # the same ids every run, so the file doesn't change needlessly
    })
    tk.select({"measureRange": BARS})
    tk.loadFile(SOURCE)
    svg = tk.renderToSVG(1)
    svg = re.sub(r"<\?xml[^>]*\?>\s*", "", svg)
    svg = re.sub(r"\s*<desc>.*?</desc>", "", svg, flags=re.S)
    svg = svg.replace("<svg ", '<svg role="img" aria-label="The first four bars of Variation I, engraved for piano." ', 1)
    return svg.strip()


def main():
    page = open(PAGE, encoding="utf-8").read()
    if START not in page or END not in page:
        raise SystemExit(f"{PAGE} has no '{START}' ... '{END}' lines")
    svg = engrave()
    before, rest = page.split(START, 1)
    after = rest.split(END, 1)[1]
    open(PAGE, "w", encoding="utf-8").write(before + START + "\n" + svg + "\n        " + END + after)
    print(f"index.html: excerpt bars {BARS}, {svg.count('class=\"note\"')} notes, "
          f"{svg.count('class=\"system\"')} lines, {len(svg) // 1024} KB")


if __name__ == "__main__":
    main()
