"""Play a piece again from its settings file, exactly as it was made.

usage (from the top of the repository; paths are relative to music/k265):
    python3 scripts/k265/replay.py midi/settings/k265_thema.json --out out/k265_thema.mp3

A settings file is the full recipe of one performance: the tempo, the time of every beat, the loudness
change of every bar, the shaping and the reverb. This script applies it to the notes (k265_data.py) and
writes the MP3 and, beside it, the performed MIDI. To change a performance, copy its settings file, edit
the copy and replay it. Nothing is overwritten: the script stops if the MP3 or its MIDI already exists.
"""
import os, json, argparse, warnings, numpy as np
from itertools import groupby
import common as C, humanize, humanize_style as H
warnings.filterwarnings('ignore')
SHAPE_KEYS = ('art_bars', 'rh_bar_vel', 'lh_bar_vel', 'staccato_bars', 'staccato_art', 'trill_bars', 'last_bar_art',
              'vel_floor', 'lh_triplet_swell', 'sixteenth_vel', 'separate_repeated_notes', 'art_long_notes',
              'beat_warp', 'pedal_bars', 'extra_trills', 'fermata_holds', 'even_grace_bars', 'legato_pedal_bars')
# per-piece shaping (lessons_render.py --shape) saved in a settings file and replayed here


def perform_kwargs(pc, st, bt, bar_vel, echo, extra=None):
    use_echo = st.get('echo', not st['loudness'])          # lessons rules say echo explicitly
    return dict(bpm=pc['bpm'], echo_repeats=echo if use_echo else None,
                gentle_start=pc.get('gentle_start', False) and not st['timing'],
                tonic=pc.get('tonic', 'C'), beats_per_bar=pc.get('beats_per_bar', 2),
                beat_times=bt, bar_vel=bar_vel, lh_vel=st['lh_vel'], trills=st['trills'],
                repeat_ranges=echo, seed=st['seed'], **(extra or {}))

def abspath(p): return p if os.path.isabs(p) else os.path.join(C.ROOT, p)

def from_settings(path, out):
    out = abspath(out)
    humanize.check_new(out)
    with open(abspath(path)) as f: rec = json.load(f)
    if 'soundfont' in rec:
        midi = humanize.render_version(
            abspath(rec['midi']), out, sf2=abspath(rec['soundfont']),
            hall=rec.get('reverb', 'hall'), peak_db=rec.get('peak_db', -1.0),
        )
        print(f'written {out} and {midi} (from {path})')
        return
    pc = C.D.PIECES[rec['piece']]
    if 'play_repeats' in rec:
        order, passes = C.order_for(pc['bars'], rec['play_repeats'])
        echo = []
        for pass_number, group in groupby(enumerate(passes, start=1), key=lambda item: item[1]):
            bars = [bar for bar, _ in group]
            if pass_number == 2:
                echo.append((bars[0], bars[-1]))
    else:
        order, echo = C.K.playback_order(pc['bars'])
    ps = C.score_stream(pc, order); mid = os.path.join(C.WORK, f'replay_{rec["piece"]}.mid')
    bt = np.array(rec['beat_times']) if rec['beat_times'] is not None else None
    extra = {k: rec[k] for k in SHAPE_KEYS if k in rec}
    H.perform(ps, mid, **perform_kwargs(pc, rec['style'], bt, np.array(rec['bar_vel']), echo, extra))
    midi = humanize.render_version(mid, out, hall=rec.get('reverb', 'hall'), peak_db=rec.get('peak_db', -1.0))
    print(f'written {out} and {midi} (from {path})')

if __name__ == '__main__':
    ap = argparse.ArgumentParser(description='Play a piece again from its settings file.')
    ap.add_argument('settings', help='the settings file, e.g. midi/settings/k265_thema.json')
    ap.add_argument('--out', required=True, help='the MP3 to write, e.g. out/k265_thema.mp3')
    a = ap.parse_args()
    from_settings(a.settings, a.out)
