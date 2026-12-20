"""Full scores of K. 265 (Thema + Variations I-XII) as single PDFs, built from the 13 MusicXML files in XML/,
with a title at the top of page 1. Engraving rules (Letter pages, margins, page numbers at the bottom, no
tuplet numbers, space under trills, widows/orphans): Docs/engraving_rules.md.

usage: python3 Scripts/full_score.py [continuous | --landscape] [--force] [--no-turn-rules]
       --no-turn-rules: running score without the widow/orphan rules, written to k265_full_score_no_turn_rules.pdf

  Scores/k265_full_score.pdf
      All pieces running on, as in a printed edition. Each piece starts on a new line with its name above it
      and keeps the line breaks of its single score. Pages fill automatically, with one rule: a piece that
      would leave a single line at the top of the next page (widow), or start with a single line at the
      bottom of a page (orphan), starts on a new page instead.
  Scores/full_score_landscape.pdf
      Experimental landscape edition with longer systems.
How it works: the selected MusicXML files are joined into one score (both hands appended bar by bar),
with the piece's name above its first bar and a line break wherever its single score has one. Verovio
engraves it with "breaks: line" (our line breaks, pages filled automatically); it ignores encoded page
breaks in that mode, so a new page is made by starting a new "chunk": the pieces from there on are
joined and engraved separately and the pages appended. Page 1 gets the title (drawn into its SVG, the music
moved down a little), every page a page number at the bottom.

Nothing is overwritten unless --force is given. Temporary files go to a temp folder.
"""
import os, sys, re, tempfile, functools
import xml.etree.ElementTree as ET
from score_layout import (
    FINALE_PAGE_BREAK, LETTER, LETTER_PDF, add_page_number, bars_per_system,
    hide_tuplet_labels, lighten_meter_weight,
)

HERE = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.join(os.path.dirname(os.path.dirname(HERE)), 'music', 'k265')
NAMES = ['thema'] + [f'var{i}' for i in range(1, 13)]
LABELS = ['Thema Andante'] + [f'Variation {i}' for i in range(1, 13)]
LABELS[11] += ' Adagio'; LABELS[12] += ' Allegro'
def _title_fields(path=os.path.join(HERE, 'variation_title.md')):
    """Title, subtitle and author from Docs/variation_title.md ('Key: value' lines; edit there and rebuild)."""
    f = {}
    for line in open(path, encoding='utf-8'):
        if ':' in line:
            k, v = line.split(':', 1); f[k.strip().lower()] = re.sub(r'"([^"]*)"', '\u201c\\1\u201d', v.strip())
    return f['title'], f['subtitle'], f['author']
TITLE, SUBTITLE, COMPOSER = _title_fields()
BYLINE = f'{COMPOSER}, K. 265'
SCORES, XMLDIR = os.path.join(ROOT, 'scores'), os.path.join(ROOT, 'xml')
OUT_CONT = os.path.join(SCORES, 'k265_full_score.pdf')
OUT_LANDSCAPE = os.path.join(SCORES, 'full_score_landscape.pdf')
# Page and engraving rules (see Docs/engraving_rules.md). Verovio units are tenths of a mm.
VEROVIO = {**LETTER, "spacingSystem": 2, "spacingBraceGroup": 9}
LANDSCAPE = {
    **VEROVIO, "pageWidth": LETTER["pageHeight"], "pageHeight": LETTER["pageWidth"],
    "pageMarginLeft": 160, "pageMarginRight": 160, "systemMaxPerPage": 4,
}
LANDSCAPE_PDF = {"output_width": LETTER_PDF["output_height"], "output_height": LETTER_PDF["output_width"]}


def xml_of(name): return os.path.join(XMLDIR, f'k265_{name}.musicxml')

def check_out(path):
    if os.path.exists(path) and '--force' not in sys.argv:
        sys.exit(f'{path} exists; use --force to replace it')

# ------------------------------------------------------------------ layout of the single scores
@functools.lru_cache(None)
def piece_systems(name, landscape=False):
    """Choose line breaks for the requested edition."""
    root = ET.parse(xml_of(name)).getroot()
    count = len(root.findall('./part[1]/measure'))
    if landscape:
        if name == 'var12' and count == 36:
            # Give the continuous sixteenths in the first half shorter systems.
            return [4, 4, 4, 4, 5, 5, 5, 5]
        bars, longer_systems = divmod(count, 4)
        return [bars + (index < longer_systems) for index in range(4)]
    return bars_per_system(count, root.findtext('movement-title'))


def _sig(e): return ET.tostring(e)

def track_attributes(measure, st):
    """Remember the key, time and clefs in force after this bar (per part)."""
    for a in measure.findall('attributes'):
        for tag in ('key', 'time'):
            e = a.find(tag)
            if e is not None: st[tag] = _sig(e)
        for c in a.findall('clef'): st['clef' + c.get('number', '1')] = _sig(c)

def drop_repeated_attributes(measure, st):
    """A piece's first bar restates key, time and clefs; drop those that do not change, so no
    courtesy signs are printed at the end of the previous piece."""
    for a in measure.findall('attributes'):
        for tag in ('key', 'time'):
            e = a.find(tag)
            if e is not None and st.get(tag) == _sig(e): a.remove(e)
        for c in a.findall('clef'):
            if st.get('clef' + c.get('number', '1')) == _sig(c): a.remove(c)

def merged_musicxml(names, path, title, landscape=False):
    """Join the given pieces into one MusicXML file. Each piece gets its name above its first bar and the
    line breaks for the edition. (The title argument is kept for compatibility.)"""
    base = ET.parse(xml_of(names[0])); root = base.getroot()
    for tag in ('work/work-title', 'movement-title'): root.find(tag).text = TITLE
    root.find('identification/creator').text = COMPOSER
    dst_parts = root.findall('part'); state = [{}, {}]
    for i, name in enumerate(names):
        tree = base if i == 0 else ET.parse(xml_of(name))
        src_parts = tree.getroot().findall('part')
        assert len(src_parts) == len(dst_parts) == 2, name
        bars = piece_systems(name, landscape)
        starts = [sum(bars[:j]) for j in range(len(bars))]    # first bar of each line in the single score
        for k, (dst, src) in enumerate(zip(dst_parts, src_parts)):
            ms = src.findall('measure'); first = ms[0]
            assert len(ms) == sum(bars), f'{name}: {len(ms)} bars, layout has {sum(bars)}'
            for st in starts:
                if i == 0 and st == 0:
                    continue
                break_type = 'new-page' if not landscape and names == ['var12'] and st == FINALE_PAGE_BREAK else 'new-system'
                ms[st].insert(0, ET.Element('print', {break_type: 'yes'}))
            if k == 0:                                          # piece name above the right hand's first bar
                d = ET.Element('direction', {'placement': 'above'})
                w = ET.SubElement(ET.SubElement(d, 'direction-type'), 'words', {'font-weight': 'bold', 'font-size': '13'})
                w.text = LABELS[NAMES.index(name)]
                first.insert(next(j for j, e in enumerate(first) if e.tag == 'note'), d)
            if i > 0:
                drop_repeated_attributes(first, state[k])
                for m in ms: dst.append(m)
            for m in ms: track_attributes(m, state[k])
    hide_tuplet_labels(root)
    base.write(path, encoding='utf-8', xml_declaration=True)

# ------------------------------------------------------------------ engraving
# Page-1 title block, top to bottom: title, subtitle (with some space), author + K. 265.
# Verovio engraves page 1 without a header. title_svg() moves its music down
# by TITLE_SHIFT and draws the title within the top margin guides. SVG units are 1/100 mm,
# y measured from the top of the (moved) music area.
TITLE_SHIFT = 2020
TITLE_STYLE = [(TITLE, -1800, 760, ' font-weight="bold"'), (BYLINE, -1100, 380, '')]   # subtitle left out for now (user)
LABEL_RAISE = 300                                               # piece labels 3 mm higher than verovio puts them

def title_svg(svg):
    """Add the title block to page 1 and move its music down to make room."""
    m = re.search(r'<g class="page-margin" transform="translate\((\d+), (\d+)\)">', svg); assert m, 'page-margin not found'
    x = (int(re.search(r'viewBox="0 0 (\d+) ', svg).group(1)) - 2 * int(m.group(1))) // 2   # centre of the music area
    text = ''.join(f'<text x="{x}" y="{y}" text-anchor="middle" font-family="Times, serif" font-size="{size}px"{style}>{txt}</text>'
                   for txt, y, size, style in TITLE_STYLE)
    return (svg[:m.start()] + f'<g class="page-margin" transform="translate({m.group(1)}, {int(m.group(2)) + TITLE_SHIFT})">'
            + text + svg[m.end():])

def labels_svg(svg):
    """Piece labels: left-aligned with the start of the line (verovio puts them over the first note) and a
    little higher."""
    m = re.search(r'class="staff"[^>]*>\s*<path d="M(\d+) ', svg)
    if not m: return svg
    left = m.group(1)
    pat = (r'(class="dir">\s*<text x=")\d+(" y=")(\d+)(" font-size="0px">\s*<tspan[^>]*font-weight="bold">\s*'
           r'<tspan[^>]*class="text">\s*<tspan font-size="\d+px">)(' + '|'.join(re.escape(l) for l in LABELS) + r')<')
    return re.sub(pat, lambda k: f'{k.group(1)}{left}{k.group(2)}{int(k.group(3)) - LABEL_RAISE}{k.group(4)}{k.group(5)}<', svg)

def engrave_chunk(names, title, tmp, landscape=False):
    """Engrave the pieces `names` as one run of pages. Returns (SVG pages, the piece index of every line, per page)."""
    import verovio
    xml = os.path.join(tmp, 'chunk.musicxml'); merged_musicxml(names, xml, title, landscape)
    breaks = "encoded" if not landscape and names == ['var12'] else "line"
    options = LANDSCAPE if landscape else VEROVIO
    tk = verovio.toolkit(); tk.setOptions({**options, "header": "none", "breaks": breaks})
    tk.loadFile(xml)
    svgs = [tk.renderToSVG(i + 1) for i in range(tk.getPageCount())]
    svgs = [lighten_meter_weight(labels_svg(s)) for s in svgs]
    if title: svgs[0] = title_svg(svgs[0])
    owner = [NAMES.index(n) for n in names for _ in piece_systems(n, landscape)]
    counts = [s.count('class="system"') for s in svgs]
    assert sum(counts) == len(owner), f'{names}: verovio made {sum(counts)} lines, expected {len(owner)}'
    pages, k = [], 0
    for c in counts: pages.append(owner[k:k + c]); k += c
    return svgs, pages

def widow(pages):
    """The first piece split badly across a page turn: it leaves a single line at the top of the next page
    (widow), or it starts with a single line at the bottom of a page (orphan). Only pieces that begin
    part-way down a page are returned (moving one that already starts a page would not help); None if none."""
    for p in range(1, len(pages)):
        pc = pages[p][0]
        if pages[p - 1][-1] == pc and (pages[p].count(pc) == 1 or pages[p - 1].count(pc) == 1):
            begins = next(q for q in range(len(pages)) if pc in pages[q])
            if pages[begins][0] != pc: return pc               # it begins part-way down a page: move it
    return None

def layout(landscape=False):
    """Engrave the continuous score, starting new pages to avoid widows or orphans."""
    out, log, start = [], [], 0
    use_turn_rules = '--no-turn-rules' not in sys.argv
    # Start the finale on its own page so its 3/4 does not appear at the end of the Adagio.
    finale = NAMES.index('var12')
    with tempfile.TemporaryDirectory() as tmp:
        while start < len(NAMES):
            end = finale if use_turn_rules and start < finale else len(NAMES)
            svgs, pages = engrave_chunk(NAMES[start:end], start == 0, tmp, landscape)
            w = widow(pages) if use_turn_rules else None
            if w is None:
                nxt = end
            else:
                log.append(f'{LABELS[w]} would have a single line on one side of a page turn: it starts a new page')
                svgs, pages = engrave_chunk(NAMES[start:w], start == 0, tmp, landscape); nxt = w
            out += list(zip(svgs, pages)); start = nxt
    return out, log

# ------------------------------------------------------------------ PDF assembly
def assemble(pages, out, landscape=False):
    """Write the numbered US Letter pages as one PDF."""
    import cairosvg
    from pypdf import PdfReader, PdfWriter
    dimensions = LANDSCAPE_PDF if landscape else LETTER_PDF
    writer = PdfWriter()
    with tempfile.TemporaryDirectory() as tmp:
        for i, (svg, _) in enumerate(pages):
            pdf = os.path.join(tmp, f'p{i}.pdf'); cairosvg.svg2pdf(bytestring=svg.encode(), write_to=pdf, **dimensions)
            page = PdfReader(pdf).pages[0]
            add_page_number(page, i + 1)
            writer.add_page(page)
        writer.add_metadata({'/Title': f'Mozart, {TITLE}, K. 265', '/Author': COMPOSER})
        with open(out, 'wb') as f: writer.write(f)

def summary(pages):
    """Which pieces are on which page, e.g. 'p3: Var. III, Var. IV'."""
    return [f'p{i + 1}: ' + ', '.join(f'{LABELS[pc]} ({owners.count(pc)})' for pc in dict.fromkeys(owners))
            for i, (_, owners) in enumerate(pages)]

def continuous(landscape=False):
    out = OUT_LANDSCAPE if landscape else OUT_CONT
    if '--no-turn-rules' in sys.argv:
        out = out.replace('.pdf', '_no_turn_rules.pdf')
    check_out(out)
    pages, log = layout(landscape)
    assemble(pages, out, landscape)
    print('\n'.join(log + summary(pages))); print('written', out, f'({len(pages)} pages)')

if __name__ == '__main__':
    args = set(sys.argv[1:])
    if args - {'continuous', '--landscape', '--force', '--no-turn-rules'}:
        sys.exit('usage: full_score.py [continuous | --landscape] [--force] [--no-turn-rules]')
    continuous(landscape='--landscape' in args)
