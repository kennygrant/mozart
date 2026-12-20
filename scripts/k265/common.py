"""Shared helpers for the K. 265 performing scripts: folders, repeats and playing order.

Paths are relative to this work's folder, music/k265. Temporary files (MIDI, WAV,
cached arrays) go to a scratch folder outside the project: $K265_WORK or <system temp>/k265_analysis.
"""
import os, sys, tempfile, numpy as np

HERE = os.path.dirname(os.path.abspath(__file__))
SCRIPTS = HERE                                  # all the scripts are in this one folder
ROOT = os.path.join(os.path.dirname(os.path.dirname(HERE)), 'music', 'k265')   # this work's files
sys.path.insert(0, SCRIPTS)
import k265_build as K, k265_data as D          # noqa: E402

WORK = os.environ.get('K265_WORK', os.path.join(tempfile.gettempdir(), 'k265_analysis'))
os.makedirs(WORK, exist_ok=True)

# ---------------------------------------------------------------- notes and MIDI
def notes_from_midi(path):
    """All notes of a MIDI file as an array of rows (onset_s, duration_s, midi_pitch, velocity)."""
    import mido
    m = mido.MidiFile(path); t = 0.0; on = {}; out = []
    for msg in m:
        t += msg.time
        if msg.type == 'note_on' and msg.velocity > 0:
            on[(msg.channel, msg.note)] = (t, msg.velocity)
        elif msg.type in ('note_off', 'note_on') and (msg.channel, msg.note) in on:
            s, v = on.pop((msg.channel, msg.note)); out.append((s, t - s, msg.note, v))
    return np.array(sorted(out))

def write_midi(notes, path):
    """Write note rows (onset_s, dur_s, pitch, vel) as a MIDI file at 120 bpm (1 s = 960 ticks)."""
    import mido
    mf = mido.MidiFile(ticks_per_beat=480); tr = mido.MidiTrack(); mf.tracks.append(tr)
    tr.append(mido.MetaMessage('set_tempo', tempo=500000))
    tr.append(mido.Message('program_change', program=0, time=0))
    ev = []
    for on, du, p, v in notes:
        ev.append((on, 1, int(p), int(v))); ev.append((on + du, 0, int(p), 0))
    ev.sort(key=lambda e: (e[0], e[1])); last = 0
    for t, kind, p, v in ev:
        tick = int(round(max(0.0, t) * 960)); tr.append(mido.Message('note_on', note=p, velocity=v, time=tick - last)); last = tick
    tr.append(mido.MetaMessage('end_of_track', time=0)); mf.save(path)

# ---------------------------------------------------------------- score, repeats
def sections(bars):
    """Repeat sections of a piece: list of (start, end_inclusive, e1_bars, e2_bars)."""
    out, start, i, n = [], 0, 0, len(bars)
    while i < n:
        fl = bars[i].get('flags', set())
        if 'rs' in fl: start = i
        if 're' in fl:
            e1 = [j for j in range(start, i + 1) if 'e1' in bars[j].get('flags', set())]
            j = i + 1; e2 = []
            while j < n and 'e2' in bars[j].get('flags', set()): e2.append(j); j += 1
            out.append((start, i, e1, e2)); i = j; start = j; continue
        i += 1
    return out

def order_for(bars, take):
    """Playback order taking repeat k iff take[k]. Returns (order of bar indices, pass number per entry)."""
    secs = sections(bars); order, passno = [], []
    i, n, k = 0, len(bars), 0
    while i < n:
        if k < len(secs) and i == secs[k][0]:
            s, e, e1, e2 = secs[k]
            body = [j for j in range(s, e + 1) if j not in e1]
            if take[k]:
                first = list(range(s, e + 1)); order += first; passno += [1] * len(first)
                order += body + e2; passno += [2] * len(body + e2)
            else:
                once = body + e2; order += once; passno += [1] * len(once)
            i = (e2[-1] + 1) if e2 else e + 1; k += 1
            continue
        order.append(i); passno.append(1); i += 1
    return order, passno

def beats_per_bar(piece):
    return {'2/4': 2, '3/4': 3}[piece.get('ts', '2/4')]

def score_stream(piece, order):
    return K.join_ties(K.build(piece['title'], piece['bars'], piece.get('ts', '2/4'), piece.get('ks', 0),
                               engrave=False, order=order))

def score_notes(piece, order):
    """Score notes for a playback order as rows (offset_q, dur_q, pitch, 64), plus bar start offsets."""
    s = score_stream(piece, order); rows = []
    for part in s.parts:
        for n in part.flatten().notes:
            off = float(n.getOffsetInHierarchy(part)); du = float(n.quarterLength)
            if n.duration.isGrace: off -= 0.12; du = 0.12
            for p in n.pitches: rows.append((off, max(du, 0.1), p.midi, 64))
    starts = np.arange(len(order) + 1) * beats_per_bar(piece)
    return np.array(sorted(rows)), starts


# ---------------------------------------------------------------- our own performance
def our_performance(name, perform_kwargs=None, mp3=None):
    """Our expressive performance of a piece with the current humanize.py, as note rows.
    The MIDI goes to the scratch folder; if mp3 is given, the audio is rendered there too."""
    import humanize
    pc = D.PIECES[name]; order, echo = K.playback_order(pc['bars'])
    ps = score_stream(pc, order)
    mid = os.path.join(WORK, f'ours_{name}.mid')
    kw = dict(bpm=pc['bpm'], echo_repeats=echo, gentle_start=pc.get('gentle_start', False),
              tonic=pc.get('tonic', 'C'), beats_per_bar=pc.get('beats_per_bar', 2))
    kw.update(perform_kwargs or {})
    humanize.perform(ps, mid, **kw)
    if mp3: humanize.render_audio(mid, mp3)
    return notes_from_midi(mid)
