"""Builder for Mozart K. 265: MusicXML + PDF score + expressive MP3 and its MIDI for each piece in k265_data.PIECES.
Run:  python3 scripts/k265/k265_build.py var12   (or: thema var1 ... / all); everything is written to music/k265/out/

Bar notation (one string per hand per bar; tokens separated by spaces):
  pitch/dur[mods]   pitch = C5, F#4, Bb3, chord C4+E4, rest r
  dur  = 1 2 4 8 16 32 64, optional '.' (dotted), optional 't' (triplet), e.g. 8. 16 8t
  mods = '~' trill, '_' tie to next, '^' fermata, 'g' grace note (dur = its written value)
  !p !f !pp !mf ...  dynamic at that point;  ' | ' separates two voices in the bar.
Each bar is a dict: {'rh': str, 'lh': str, 'flags': set}
  flags: 'rs' repeat start, 're' repeat end, 'e1' 1st ending, 'e2' 2nd ending, 'final' final barline
  clef changes: bar['clef'] = {'lh': 'treble'} (see C() in k265_data.py)
"""
import music21 as m, copy, verovio, cairosvg
from music21 import stream, note, chord, key, meter, clef, bar, layout, metadata, dynamics, spanner, expressions, duration

DUR = {'1': 'whole', '2': 'half', '4': 'quarter', '8': 'eighth', '16': '16th', '32': '32nd', '64': '64th'}

def parse_dur(s):
    trip = s.endswith('t'); s = s.rstrip('t')
    dots = s.count('.'); base = s.replace('.', '')
    d = duration.Duration(DUR[base], dots=dots)
    if trip: d.appendTuplet(duration.Tuplet(3, 2))
    return d

def parse_voice(txt):
    """returns list of music21 objects (notes/chords/rests/dynamics) in order"""
    out = []
    for tok in txt.split():
        if tok.startswith('!'):
            out.append(dynamics.Dynamic(tok[1:])); continue
        p, d = tok.split('/')
        mods = ''
        while d and d[-1] in '~_^g':
            mods = d[-1] + mods; d = d[:-1]
        if p in ('r', 'x'):
            n = note.Rest()
            if p == 'x': n.style.hideObjectOnPrint = True
        elif '+' in p:
            n = chord.Chord(p.split('+'))
        else:
            n = note.Note(p)
        n.duration = parse_dur(d)
        if 'g' in mods: n = n.getGrace()
        if '~' in mods: n.expressions.append(expressions.Trill())
        if '^' in mods:
            fermata = expressions.Fermata()
            fermata.type = 'upright'
            n.expressions.append(fermata)
        if '_' in mods: n.tie = m.tie.Tie('start')
        out.append(n)
    return out

def fill_measure(ms, txt):
    voices = [v.strip() for v in txt.split('|')]
    if len(voices) == 1:
        off = 0.0
        for o in parse_voice(voices[0]):
            ms.insert(off, o)
            if not isinstance(o, dynamics.Dynamic): off += o.quarterLength
    else:
        for i, vt in enumerate(voices):
            v = stream.Voice(id=str(i + 1)); off = 0.0
            sd = 'up' if i == 0 else ('down' if i == len(voices) - 1 else None)
            for o in parse_voice(vt):
                if sd and hasattr(o, 'stemDirection') and not isinstance(o, note.Rest): o.stemDirection = sd
                v.insert(off, o)
                if not isinstance(o, dynamics.Dynamic): off += o.quarterLength
            ms.insert(0, v)

def fix_ties(p):
    """mark tie stops on the note following a tie start (same pitch)"""
    ns = [n for n in p.recurse().notes if not n.duration.isGrace]
    for i, n in enumerate(ns):
        if n.tie is not None and n.tie.type == 'start':
            for nxt in ns[i + 1:]:
                if [x.nameWithOctave for x in nxt.pitches] == [x.nameWithOctave for x in n.pitches] and \
                   nxt.getOffsetInHierarchy(p) >= n.getOffsetInHierarchy(p) + n.quarterLength - 1e-6:
                    if nxt.tie is None: nxt.tie = m.tie.Tie('stop')
                    elif nxt.tie.type == 'start': nxt.tie = m.tie.Tie('continue')
                    break

def fix_accidentals(p, ks):
    """Show accidentals like a printed edition: once per bar per pitch, courtesy naturals after altered bars."""
    kalt = {pp.step: pp.accidental.alter for pp in ks.alteredPitches}
    prev_bar = {}
    for ms in p.getElementsByClass('Measure'):
        state = {}
        notes = sorted(ms.recurse().notes, key=lambda n: n.getOffsetInHierarchy(ms))
        for n in notes:
            tied_in = n.tie is not None and n.tie.type in ('stop', 'continue')
            for pt in n.pitches:
                k = pt.step + str(pt.octave)
                alter = pt.accidental.alter if pt.accidental else 0.0
                expected = state.get(k, kalt.get(pt.step, 0.0))
                if tied_in:
                    if pt.accidental: pt.accidental.displayStatus = False
                    state[k] = alter; continue
                if alter == expected:
                    courtesy = k not in state and k in prev_bar and prev_bar[k] != alter
                    if courtesy:
                        if pt.accidental is None: pt.accidental = m.pitch.Accidental('natural')
                        pt.accidental.displayStatus = True
                    elif pt.accidental is not None:
                        pt.accidental.displayStatus = False
                else:
                    if pt.accidental is None: pt.accidental = m.pitch.Accidental('natural')
                    pt.accidental.displayStatus = True
                state[k] = alter
        prev_bar = {k: v for k, v in state.items() if v != kalt.get(k[0], 0.0)}

def build(title, bars, ts='2/4', ks=0, engrave=True, order=None):
    order = order if order is not None else list(range(len(bars)))
    keysig = key.KeySignature(ks)
    parts = []
    for hand, cl in (('rh', clef.TrebleClef()), ('lh', clef.BassClef())):
        p = stream.Part(); e1, e2 = [], []
        num = 0
        for idx, bi in enumerate(order):
            b = bars[bi]; fl = b.get('flags', set())
            if 'e2' not in fl: num += 1
            ms = stream.Measure(number=num)
            if idx == 0:
                ms.insert(0, copy.deepcopy(cl)); ms.insert(0, copy.deepcopy(keysig)); ms.insert(0, meter.TimeSignature(ts))
            if 'clef' in b and hand in b['clef']:
                ms.insert(0, clef.TrebleClef() if b['clef'][hand] == 'treble' else clef.BassClef())
            fill_measure(ms, b[hand])
            if engrave:
                if 'rs' in fl: ms.leftBarline = bar.Repeat(direction='start')
                if 're' in fl: ms.rightBarline = bar.Repeat(direction='end')
                if 'final' in fl: ms.rightBarline = bar.Barline('final')
                if 'e1' in fl: e1.append(ms)
                if 'e2' in fl: e2.append(ms)
            p.append(ms)
        if engrave:
            if e1: p.insert(0, spanner.RepeatBracket(e1, number=1))
            if e2: p.insert(0, spanner.RepeatBracket(e2, number=2))
        fix_ties(p)
        if engrave: fix_accidentals(p, keysig)
        parts.append(p)
    s = stream.Score(parts); s.insert(0, layout.StaffGroup(parts, symbol='brace'))
    s.metadata = metadata.Metadata(title=title, composer='W. A. Mozart, K. 265')
    return s

def join_ties(score):
    """Join every tied note to the note it is tied to, for playing: one long note in place of the two
    (or more). The tied-to note is the next note of the same pitches that starts exactly where the tied
    note ends, in the same voice if there is one, else in another voice of that hand.

    This replaces music21's stripTies, which looks at all the voices of a hand as a single line: where
    two voices are tied at once it joined notes to the wrong partner, so some notes were held too long
    and others were not played (Variations II, IV, VIII and IX; found 20 Dec 2026)."""
    from music21.common.numberTools import opFrac
    for p in score.parts:
        notes = [n for n in p.recurse().notes if not n.duration.isGrace]
        start = [opFrac(n.getOffsetInHierarchy(p)) for n in notes]
        names = [[x.nameWithOctave for x in n.pitches] for n in notes]
        voice = [id(n.activeSite) for n in notes]
        tied = [n.tie is not None and n.tie.type in ('start', 'continue') for n in notes]   # tied to a later note
        gone = set()
        for i in sorted(range(len(notes)), key=lambda k: start[k]):
            if i in gone or not tied[i]: continue
            last = i
            while tied[last]:
                end = opFrac(start[i] + notes[i].quarterLength)
                found = [k for k in range(len(notes)) if k != i and k not in gone and names[k] == names[i]
                         and abs(start[k] - end) < 1e-6]
                if not found: break
                found.sort(key=lambda k: voice[k] != voice[last])          # the same voice first
                last = found[0]; gone.add(last)
                notes[i].quarterLength = opFrac(notes[i].quarterLength + notes[last].quarterLength)
            notes[i].tie = None
        for k in gone: p.remove(notes[k], recurse=True)
    return score

def playback_order(bars):
    """Expand repeats and 1st/2nd endings. Returns (order, echo) where echo lists 1-based
    playback-bar ranges of every second pass (played as softer echoes)."""
    order, echo, start, i, n = [], [], 0, 0, len(bars)
    while i < n:
        fl = bars[i].get('flags', set())
        if 'rs' in fl: start = i
        order.append(i)
        if 're' in fl:
            e1 = [j for j in range(start, i + 1) if 'e1' in bars[j].get('flags', set())]
            body = [j for j in range(start, i + 1) if j not in e1]
            j = i + 1; e2 = []
            while j < n and 'e2' in bars[j].get('flags', set()): e2.append(j); j += 1
            second = body + e2
            echo.append((len(order) + 1, len(order) + len(second)))
            order += second
            i = j; start = j
            continue
        i += 1
    return order, echo

def engrave_pdf(xml, pdf):
    """Engrave an individual US Letter score with the shared book layout."""
    import shutil
    import xml.etree.ElementTree as ET
    from itertools import accumulate
    from score_layout import (
        FINALE_PAGE_BREAK, LETTER, LETTER_PDF, add_page_number, bars_per_system,
        hide_tuplet_labels, lighten_meter_weight, raise_page_music, raise_standalone_title,
        remove_running_page_header,
    )

    root = ET.parse(xml).getroot()
    hide_tuplet_labels(root)
    title = root.findtext('movement-title')
    finale = title == 'Variation XII (Allegro)'
    for part in root.findall('part'):
        measures = part.findall('measure')
        starts = set(list(accumulate(bars_per_system(len(measures), title)))[:-1])
        for index, measure in enumerate(measures):
            for layout in measure.findall('print'):
                layout.attrib.pop('new-system', None)
                layout.attrib.pop('new-page', None)
            if index in starts:
                break_type = 'new-page' if finale and index == FINALE_PAGE_BREAK else 'new-system'
                measure.insert(0, ET.Element('print', {break_type: 'yes'}))

    toolkit = verovio.toolkit()
    toolkit.setOptions({**LETTER, 'header': 'auto', 'breaks': 'encoded'})
    if not toolkit.loadData(ET.tostring(root, encoding='unicode')):
        raise ValueError(f'Could not engrave {xml}')
    with tempfile.TemporaryDirectory() as tmp:
        pages = []
        for index in range(1, toolkit.getPageCount() + 1):
            page = os.path.join(tmp, f'p{index}.pdf')
            svg = lighten_meter_weight(toolkit.renderToSVG(index))
            if index == 1:
                svg = raise_standalone_title(svg)
                if toolkit.getPageCount() > 1:
                    svg = raise_page_music(svg, 500)
            else:
                svg = raise_page_music(remove_running_page_header(svg), 1400)
            cairosvg.svg2pdf(bytestring=svg.encode(),
                             write_to=page, **LETTER_PDF)
            pages.append(page)
        if len(pages) == 1:
            shutil.copyfile(pages[0], pdf)
        else:
            from pypdf import PdfReader, PdfWriter

            writer = PdfWriter()
            for index, path in enumerate(pages, 1):
                page = PdfReader(path).pages[0]
                add_page_number(page, index)
                writer.add_page(page)
            with open(pdf, 'wb') as output:
                writer.write(output)


def engrave_png(xml, png, width=1200):
    """Legacy: one tall PNG image of the score. No longer called by the build (PDF only, user's choice 26 Nov 2026)."""
    tk = verovio.toolkit()
    tk.setOptions({"pageWidth": 2200, "pageHeight": 6000, "scale": 45, "adjustPageHeight": True,
                   "pageMarginTop": 40, "pageMarginBottom": 30, "pageMarginLeft": 50, "pageMarginRight": 50,
                   "header": "auto", "footer": "none"})
    tk.loadFile(xml)
    pages = tk.getPageCount()
    svgs = [tk.renderToSVG(i + 1) for i in range(pages)]
    import io
    from PIL import Image
    ims = [Image.open(io.BytesIO(cairosvg.svg2png(bytestring=s.encode(), output_width=width, background_color='white'))) for s in svgs]
    H = sum(im.height for im in ims); out = Image.new('RGB', (width, H), 'white'); y = 0
    for im in ims: out.paste(im, (0, y)); y += im.height
    out.save(png)
    return pages

import os, sys, tempfile
ROOT = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), 'music', 'k265')   # this work's files
OUT = {'pdf': os.path.join(ROOT, 'scores'),
       'musicxml': os.path.join(ROOT, 'xml'), 'mp3': os.path.join(ROOT, 'audio')}

def make(name, title, bars, ts='2/4', ks=0, bpm=96, gentle_start=False, tonic='C', beats_per_bar=2, music_dir=None):
    """Build one piece: Scores/<name>.pdf, XML/<name>.musicxml, <music_dir or Music>/<name>.mp3 and its
    performed MIDI in the matching Midi/ folder. Stops before writing anything if the MP3 or MIDI exists."""
    import humanize
    audio_dir = os.path.join(ROOT, music_dir) if music_dir else OUT['mp3']
    humanize.check_new(os.path.join(audio_dir, f'{name}.mp3'))
    for d in OUT.values(): os.makedirs(d, exist_ok=True)
    xml = os.path.join(OUT['musicxml'], f'{name}.musicxml')
    s = build(title, bars, ts, ks, engrave=True)
    s.write('musicxml', xml)
    engrave_pdf(xml, os.path.join(OUT['pdf'], f'{name}.pdf'))
    return render_only(name, title, bars, ts, ks, bpm, gentle_start, tonic, beats_per_bar, music_dir)

def render_only(name, title, bars, ts='2/4', ks=0, bpm=96, gentle_start=False, tonic='C', beats_per_bar=2, music_dir=None):
    """Render just the MP3 and MIDI of a piece (Scores/ and XML/ are left untouched):
    <music_dir or Music>/<name>.mp3 and Midi/.../<name>.mid. Never overwrites either."""
    import humanize
    audio_dir = os.path.join(ROOT, music_dir) if music_dir else OUT['mp3']
    mp3 = os.path.join(audio_dir, f'{name}.mp3'); humanize.check_new(mp3)
    order, echo = playback_order(bars)
    ps = join_ties(build(title, bars, ts, ks, engrave=False, order=order))
    with tempfile.TemporaryDirectory() as tmp:
        mid = os.path.join(tmp, f'{name}.mid')
        humanize.perform(ps, mid, bpm=bpm, echo_repeats=echo, gentle_start=gentle_start, tonic=tonic, beats_per_bar=beats_per_bar)
        midi = humanize.render_version(mid, mp3)
    print(f'  {os.path.relpath(mp3, ROOT)}  +  {os.path.relpath(midi, ROOT)}')
    return order, echo

if __name__ == '__main__':
    # usage: python3 k265_build.py var12 [thema var1 ...]     or  all
    #        Writes the score PDF, MusicXML, MP3 and MIDI into music/k265/out/ (never into the published folders).
    #        add  --out out/try     to write into another folder under music/k265
    #        add  --audio-only      to make only the MP3 and MIDI
    #        add  --pdf-from-xml    to only engrave the PDF from the published xml/<name>.musicxml
    #        Stops if the MP3 or MIDI it would write already exists.
    import k265_data as D
    args = sys.argv[1:]; music_dir = None; audio_only = '--audio-only' in args
    # Everything goes into one new folder under music/k265: out/ unless --out names another.
    # The published scores/, xml/, audio/ and midi/ are never written to.
    XML_IN = OUT['musicxml']                                   # --pdf-from-xml reads the published MusicXML
    music_dir = 'out'
    if '--out' in args:
        k = args.index('--out'); music_dir = args[k + 1]; del args[k:k + 2]
    OUT['pdf'] = OUT['musicxml'] = os.path.join(ROOT, music_dir)
    if '--music' in args:
        k = args.index('--music'); music_dir = args[k + 1]; del args[k:k + 2]
    pdf_only = '--pdf-from-xml' in args
    args = [a for a in args if a not in ('--audio-only', '--pdf-from-xml')]
    names = list(D.PIECES) if args in ([], ['all']) else args
    for n in names:
        print('rendering', n)
        if pdf_only:
            nm = D.PIECES[n]['name']; os.makedirs(OUT['pdf'], exist_ok=True); engrave_pdf(os.path.join(XML_IN, f'{nm}.musicxml'), os.path.join(OUT['pdf'], f'{nm}.pdf')); continue
        if audio_only: render_only(**D.PIECES[n], music_dir=music_dir)
        else: make(**D.PIECES[n], music_dir=music_dir)
