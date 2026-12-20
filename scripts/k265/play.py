"""Play a piece of K. 265 from a player file and a settings file: the same files and the same rules
as the Go program `mozart` (see go/README.md), which can also play any MusicXML file.

usage (paths are as seen from where you run it):
    python3 scripts/k265/play.py thema --settings music/k265/midi/settings/k265_thema.json
    python3 scripts/k265/play.py var1 --player players/ligoratti.json --settings music/k265/shapes/k265_var1.json
    python3 scripts/k265/play.py var5 --player players/mozart.json --out out/var5.mp3

The three files:
  the notes        scripts/k265/k265_data.py (the pieces are thema, var1 ... var12)
  a player file    the general way of playing, for any piece: tempo habits, phrase shaping, the balance of
                   the hands, touch, the room (players/mozart.json has every rule, with a note beside each)
  a settings file  the choices made for one piece: the moment of every beat and the loudness of every bar,
                   or a "shape" (sections and passes), and anything of the player's to change for this piece

The layers, last word last: the defaults, the player, the piece's settings. What the settings give outright
(beat_times, bar_vel) wins over the player's rules. With neither a player nor settings the piece is played
plainly.

Writes the MP3 (default music/k265/out/k265_<piece>.mp3), the MIDI beside it, and <name>.played.json, a
complete settings file of exactly what was played. Nothing is replaced unless --overwrite is given.
"""
import os, sys, json, math, shutil, argparse, warnings, tempfile
from itertools import groupby
import common as C, humanize, humanize_style as H
warnings.filterwarnings('ignore')

# The fields of a settings file that go to the performer as they are (bars are played bars, from 0).
SHAPE_KEYS = ('art_bars', 'rh_bar_vel', 'lh_bar_vel', 'staccato_bars', 'staccato_art', 'trill_bars', 'last_bar_art',
              'vel_floor', 'lh_triplet_swell', 'sixteenth_vel', 'separate_repeated_notes', 'art_long_notes',
              'beat_warp', 'pedal_bars', 'extra_trills', 'fermata_holds', 'even_grace_bars', 'legato_pedal_bars')
# The player's touch, from the style, passed to the performer when given.
TOUCH_KEYS = ('melody_vel', 'accompaniment_vel', 'phrase_swell', 'beat_accent', 'echo_vel', 'touch',
              'timing_jitter', 'vel_jitter', 'melody_lead')
PLAIN_STYLE = dict(trills='all', seed=7, lh_vel=0, timing=False, loudness=False)


def load_json(path):
    """A JSON file, without the keys beginning with "_" (notes for the reader)."""
    with open(path) as f:
        data = json.load(f)
    return {k: v for k, v in data.items() if not k.startswith('_')}


def load_player(path):
    """A player file: the "style" part of a settings file on its own, or a whole settings file (its style)."""
    data = load_json(path)
    if isinstance(data.get('style'), dict):
        data = data['style']
    return {k: v for k, v in data.items() if not k.startswith('_')}


# ---------------------------------------------------------------- bars, passes, numbers

def playing(pc, rec):
    """The playing order, the 1-based (first, last) played bars of each second pass, and each played bar's pass."""
    take = rec.get('play_repeats') or (True,) * len(C.sections(pc['bars']))
    order, passes = C.order_for(pc['bars'], take)
    second = []
    for number, group in groupby(enumerate(passes, start=1), key=lambda item: item[1]):
        bars = [bar for bar, _ in group]
        if number == 2:
            second.append((bars[0], bars[-1]))
    return order, second, passes


def bar_numbers(bars):
    """Bar numbers as a listener counts them: 1, 2, 3 ...; a second ending shares the number of the first; a coda gets none."""
    secs = C.sections(bars); numbers = [None] * len(bars); n = 0
    shares = {}
    for s, e, e1, e2 in secs:
        for k, j in enumerate(e2): shares[j] = e1[min(k, len(e1) - 1)] if e1 else None
    last = max(((e2[-1] if e2 else e) for s, e, e1, e2 in secs), default=len(bars) - 1)
    for i in range(len(bars)):
        if i > last: break
        if i in shares: numbers[i] = numbers[shares[i]] if shares[i] is not None else None
        else: n += 1; numbers[i] = n
    return numbers


# ---------------------------------------------------------------- the player's rules -> beats and loudness

TIMING_RULES = ('tempo_factor', 'mid_phrase_push', 'first_bar', 'penultimate_bar', 'ritardando', 'final_stretch',
                'slow_bars', 'slow_bars_in_phrase')


def uses_timing_rules(st):
    return any(st.get(k) not in (None, 0) for k in TIMING_RULES)


def plan(name, pc, rec):
    """The moment of every beat, the loudness offset of every played bar, and the tempo, from the player's rules.
    The same as plan() in go/cmd/mozart/player.go."""
    st = rec['style']
    order, _, _ = playing(pc, rec)
    numbers = bar_numbers(pc['bars']); bpb = C.beats_per_bar(pc); nb = len(order)
    phrase = st.get('phrase_bars') or 8
    bpm = rec.get('tempo_bpm')
    if not bpm:
        bpm = pc['bpm']
        if st.get('tempo_factor') and name not in st.get('tempo_factor_skip', ()):
            bpm *= st['tempo_factor']
    base = 60.0 / bpm
    lens = []
    for j in range(nb - 1):                                   # every played bar but the last
        number = numbers[order[j]]
        place = order[j] % phrase
        factor = 1.0
        if number:
            place = (number - 1) % phrase
            if str(number) in st.get('slow_bars', {}): factor = st['slow_bars'][str(number)]
            elif str(place + 1) in st.get('slow_bars_in_phrase', {}): factor = st['slow_bars_in_phrase'][str(place + 1)]
        if j == 0: factor *= st.get('first_bar') or 1
        if j == nb - 2: factor = max(factor, st.get('penultimate_bar') or 1)
        rit = st.get('ritardando')
        for k in range(bpb):
            pos = place + k / bpb; slowing = 1.0
            if rit and rit.get('bars') and j >= nb - 1 - rit['bars']:
                slowing = 1 + (rit['to'] - 1) * (j - (nb - 1 - rit['bars']) + (k + 1) / bpb) / rit['bars']
            lens.append(base * factor * slowing / (1 + st.get('mid_phrase_push', 0) * math.sin(math.pi * pos / phrase)))
    times = [0.0]
    for length in lens: times.append(times[-1] + length)
    last = times[-1] - times[-2] if len(times) >= 2 else base
    stretch = list(st.get('final_stretch') or [])
    inner = stretch[0] if len(stretch) > 0 else 1
    whole = stretch[1] if len(stretch) > 1 else bpb
    extra = stretch[2] if len(stretch) > 2 else 0
    start = times[-1]
    times += [start + last * inner * (k + 1) for k in range(bpb - 1)] + [start + whole * last + extra]
    vel = []
    for index in order:
        number = numbers[index]; v = 0.0
        if number:
            if str(number) in st.get('bar_vel', {}): v = float(st['bar_vel'][str(number)])
            elif str((number - 1) % phrase + 1) in st.get('bar_vel_in_phrase', {}):
                v = float(st['bar_vel_in_phrase'][str((number - 1) % phrase + 1)])
        vel.append(v)
    return times, vel, bpm


# ---------------------------------------------------------------- shapes: sections and passes -> bar by bar

def expand_shape(pc, rec, shape):
    """A shape's rules turned into rh_bar_vel, lh_bar_vel, staccato_bars, art_bars and trill_bars, plus its single
    values. The same as expandShape() in go/cmd/mozart/shape.go. A rule covers played bars chosen by "section"
    (repeated section from 1; absent or 0: the whole piece), "pass" (1, 2 or "all") and "bars" or "form_bars"
    ([first, last] bar number); it sets "vel" ramps per hand, "staccato" hands, "art" per hand and "trills"."""
    order, _, passno = playing(pc, rec)
    numbers = bar_numbers(pc['bars']); secs = C.sections(pc['bars']); nb = len(order)

    def section(b):
        for k, (s, e, e1, e2) in enumerate(secs):
            if s <= b <= (e2[-1] if e2 else e): return k + 1
        return 0

    rh, lh = [0.0] * nb, [0.0] * nb
    stacc = {'rh': set(), 'lh': set()}; art = {'rh': {}, 'lh': {}}
    mode = rec['style'].get('trills', 'all'); trill = None
    for rule in shape.get('passes', []):
        span = rule.get('form_bars', rule.get('bars'))
        idx = [j for j in range(nb)
               if (not rule.get('section') or section(order[j]) == rule['section'])
               and rule.get('pass', 'all') in ('all', passno[j])
               and (span is None or (numbers[order[j]] and span[0] <= numbers[order[j]] <= span[1]))]
        for hand, arr in (('rh', rh), ('lh', lh)):
            if hand in rule.get('vel', {}):
                v0, v1 = rule['vel'][hand]
                for k, j in enumerate(idx): arr[j] += v0 + (v1 - v0) * (k / (len(idx) - 1) if len(idx) > 1 else 0)
        for hand in rule.get('staccato', []): stacc[hand].update(idx)
        for hand, a in rule.get('art', {}).items():
            for j in idx: art[hand][j] = a
        if 'trills' in rule:
            if trill is None:                                 # start from the player's trill rule
                trill = {j for j in range(nb) if mode in ('all', '') or (mode == 'repeat' and passno[j] == 2)
                         or (mode == 'first' and passno[j] == 1)}
            trill = (trill | set(idx)) if rule['trills'] else (trill - set(idx))
    out = dict(rh_bar_vel=[float(x) for x in rh], lh_bar_vel=[float(x) for x in lh],
               staccato_bars={h: sorted(v) for h, v in stacc.items()})
    if trill is not None: out['trill_bars'] = sorted(trill)
    if any(art.values()): out['art_bars'] = {h: [[j, a] for j, a in sorted(v.items())] for h, v in art.items()}
    for k in ('staccato_art', 'last_bar_art', 'vel_floor'):
        if k in shape: out[k] = shape[k]
    return out


# ---------------------------------------------------------------- playing

def settings_for(name, player=None, settings=None):
    """The full settings a piece is played with: the layers, and the player's rules worked out."""
    pc = C.D.PIECES[name]
    rec = load_json(settings) if settings else {}
    style = dict(PLAIN_STYLE)
    if player: style.update(load_player(player))
    style.update(rec.get('style', {}))
    shape = rec.get('shape')
    if shape: style.update(shape.get('rules_override', {}))
    rec['style'] = style
    timing = rec.get('beat_times') is None and uses_timing_rules(style)
    loudness = rec.get('bar_vel') is None and ('bar_vel' in style or 'bar_vel_in_phrase' in style)
    if timing or loudness:
        times, vel, bpm = plan(name, pc, rec)
        if timing:
            rec['beat_times'], rec['tempo_bpm'] = times, bpm
            style['timing'] = True
        if rec.get('bar_vel') is None:
            rec['bar_vel'] = vel
            style['loudness'] = True
    if shape and 'rh_bar_vel' not in rec and 'lh_bar_vel' not in rec:
        rec.update(expand_shape(pc, rec, shape))
    return pc, rec


def perform(name, pc, rec, mid):
    """Write the performed MIDI of a piece played with these settings."""
    st = rec['style']
    order, second, _ = playing(pc, rec)
    bpm = pc['bpm']
    if rec.get('tempo_bpm') and rec.get('beat_times') is None: bpm = rec['tempo_bpm']
    echo = st['echo'] if 'echo' in st else not st.get('loudness')
    kw = dict(bpm=bpm, echo_repeats=second if echo else None,
              gentle_start=bool(rec.get('gentle_start')) and not st.get('timing'),
              tonic=pc.get('tonic', 'C'), beats_per_bar=C.beats_per_bar(pc), phrase_bars=st.get('phrase_bars') or 8,
              beat_times=rec.get('beat_times'), bar_vel=rec.get('bar_vel'), lh_vel=st.get('lh_vel', 0),
              trills=st.get('trills', 'all'), repeat_ranges=second, seed=st.get('seed', 7))
    kw.update({k: rec[k] for k in SHAPE_KEYS if k in rec})
    kw.update({k: st[k] for k in TOUCH_KEYS if k in st})
    H.perform(C.score_stream(pc, order), mid, **kw)


def main():
    ap = argparse.ArgumentParser(description='Play a piece of K. 265 from a player file and a settings file.')
    ap.add_argument('piece', help='thema, var1 ... var12')
    ap.add_argument('--player', help='a player file: the general way of playing (e.g. players/mozart.json)')
    ap.add_argument('--settings', help="the piece's settings file (e.g. music/k265/midi/settings/k265_thema.json)")
    ap.add_argument('--out', help='the MP3 to write (default music/k265/out/k265_<piece>.mp3)')
    ap.add_argument('--midi', action='store_true', help='write only the MIDI and the settings (no audio)')
    ap.add_argument('--overwrite', action='store_true', help='replace files that exist')
    a = ap.parse_args()
    if a.piece not in C.D.PIECES:
        sys.exit(f'{a.piece}: the pieces are ' + ', '.join(C.D.PIECES))
    out = a.out or os.path.join(C.ROOT, 'out', f'k265_{a.piece}.mp3')
    if not out.lower().endswith('.mp3'): sys.exit(f'{out}: the audio is written as MP3; use a name ending .mp3')
    base = os.path.splitext(out)[0]; midi, played = base + '.mid', base + '.played.json'
    for path in ([] if a.midi else [out]) + [midi, played]:
        if os.path.exists(path) and not a.overwrite:
            sys.exit(f'{path} exists; choose another --out, or add --overwrite')
    pc, rec = settings_for(a.piece, a.player, a.settings)
    os.makedirs(os.path.dirname(os.path.abspath(out)), exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        mid = os.path.join(tmp, 'performed.mid')
        perform(a.piece, pc, rec, mid)
        shutil.copyfile(mid, midi)
    rec.update(mp3=os.path.basename(out), midi=os.path.basename(midi), played_by='scripts/k265/play.py')
    with open(played, 'w') as f: json.dump(rec, f, indent=1)
    if not a.midi:
        hall = rec.get('reverb') or rec['style'].get('reverb') or ('hall' if a.settings and not a.player else humanize.DEFAULT_HALL)
        humanize.render_audio(midi, out, hall=hall, peak_db=rec.get('peak_db', -1.0))
    print(f'{pc["title"]}  ->  {midi if a.midi else out}  (+ {"" if a.midi else ".mid and "}.played.json beside it)')


if __name__ == '__main__':
    main()
