"""Render pieces with the general performance lessons drawn from the Ligoratti comparison of the Thema.

usage: python3 lessons_render.py var5 [thema var1 ... | all] --music Music/v4 [--rules ligoratti_lessons.json]
       python3 lessons_render.py thema --music Music/v6 --shape thema_shape.json

The rules (ligoratti_lessons.json, next to this script) are tied to positions in the 24-bar form that the
Thema and every variation share, so they are general lessons, not a copy of his performance:
  * tempo: our tempo x tempo_factor (not for the pieces in tempo_factor_skip); time taken in the bars before
    the cadences (slow_bars), cadence bars in tempo, second-to-last bar broadened, last chord held;
  * loudness: velocity offsets per form bar (bar_vel), no echo on repeats, lighter left hand (lh_vel);
  * trills on the repeats only (very short, as always).
Each piece is written as <music>/k265_<piece>.mp3, its MIDI in the matching Midi/ folder, with its settings in Midi/<v>/settings/, in the same
format that `replay.py` reads, so `replay.py <settings file>` re-renders it exactly.
Nothing is overwritten.

--shape FILE adds per-piece shaping on top of the lessons (see thema_shape.json): rules_override replaces
lesson values (e.g. a gradual `ritardando` over the last bars, `final_stretch`); each entry of `passes`
picks a repeat section and pass (1, 2 or "all"), optionally some form bars, and sets velocity ramps per hand
(`vel`: {"rh": [from, to], "lh": [from, to]}), `staccato` (hands), `art` ({"rh": 0.6, "lh": 0.9}: note length as a share of the written length, short = staccato, ~1 = legato) and `trills` (true/false). The resulting
per-bar values are saved in the settings file, so --from-settings replays them exactly.
"""
import os, sys, json, math, argparse, datetime, warnings, numpy as np
import common as C, humanize, humanize_style as H
from replay import perform_kwargs, abspath
warnings.filterwarnings('ignore')
RULES = os.path.join(C.HERE, 'ligoratti_lessons.json')

def load_rules(path=RULES):
    with open(path) as f: r = json.load(f)
    return {k: v for k, v in r.items() if not k.startswith('_')}

def form_bars(bars):
    """Form bar (1-24) of every score bar; 2nd-ending bars share the number of the 1st ending; coda = None."""
    secs = C.sections(bars); form = [None] * len(bars); n = 0
    e2map = {}
    for s, e, e1, e2 in secs:
        for k, j in enumerate(e2): e2map[j] = e1[min(k, len(e1) - 1)] if e1 else None
    last = max((e2[-1] if e2 else e) for s, e, e1, e2 in secs)
    for i in range(len(bars)):
        if i > last: break
        if i in e2map: form[i] = form[e2map[i]]
        else: n += 1; form[i] = n
    return form

def plan(name, R):
    """Tempo map (beat_times) and velocity offsets (bar_vel) for one piece, from the rules."""
    pc = C.D.PIECES[name]; bpb = C.beats_per_bar(pc)
    order, passno = C.order_for(pc['bars'], (True,) * len(C.sections(pc['bars'])))
    nb = len(order); form = form_bars(pc['bars'])
    bpm = pc['bpm'] * (1 if name in R['tempo_factor_skip'] else R['tempo_factor'])
    base = 60.0 / bpm; lens = []
    for j in range(nb - 1):                                    # every played bar except the last
        f = form[order[j]]
        ph = ((f - 1) % 8) if f else (order[j] % 8)
        fac = R['slow_bars'].get(str(f), 1.0) if f else 1.0
        if j == 0: fac *= R['first_bar']
        if j == nb - 2: fac = max(fac, R['penultimate_bar'])
        rit = R.get('ritardando')                             # gradual slowing into the final bar
        for k in range(bpb):
            pos = ph + k / bpb; g = 1.0
            if rit and j >= nb - 1 - rit['bars']:
                g = 1 + (rit['to'] - 1) * (j - (nb - 1 - rit['bars']) + (k + 1) / bpb) / rit['bars']
            lens.append(base * fac * g / (1 + R['mid_phrase_push'] * math.sin(math.pi * pos / 8)))
    bt = np.r_[0.0, np.cumsum(lens)]
    last = bt[-1] - bt[-2]; f1, f2, f3 = R['final_stretch']
    bt = np.r_[bt, [bt[-1] + last * f1 * (k + 1) for k in range(bpb - 1)], bt[-1] + f2 * last + f3]
    vel = np.array([float(R['bar_vel'].get(str(form[b]), 0)) if form[b] else 0.0 for b in order])
    return pc, bpb, order, passno, form, bpm, bt, vel

def apply_shape(shape, pc, order, passno, form, R):
    """Per-played-bar values from a shape file: velocity offsets per hand, staccato bars, trill bars."""
    secs = C.sections(pc['bars']); nb = len(order)
    def section(b):
        for k, (s, e, e1, e2) in enumerate(secs):
            if s <= b <= (e2[-1] if e2 else e): return k + 1
    rh, lh = np.zeros(nb), np.zeros(nb); stacc = {'rh': set(), 'lh': set()}; artmap = {'rh': {}, 'lh': {}}
    mode = R['trills']; trill = None
    for rule in shape['passes']:
        idx = [j for j in range(nb) if section(order[j]) == rule['section']
               and rule.get('pass', 'all') in ('all', passno[j])]
        if 'form_bars' in rule:
            a, b = rule['form_bars']; idx = [j for j in idx if form[order[j]] and a <= form[order[j]] <= b]
        for hand, arr in (('rh', rh), ('lh', lh)):
            if hand in rule.get('vel', {}):
                v0, v1 = rule['vel'][hand]
                for k, j in enumerate(idx): arr[j] += v0 + (v1 - v0) * (k / (len(idx) - 1) if len(idx) > 1 else 0)
        for hand in rule.get('staccato', []): stacc[hand].update(idx)
        for hand, a in rule.get('art', {}).items():           # note length as a share of the written length (short = staccato, ~1 = legato)
            for j in idx: artmap[hand][j] = a
        if 'trills' in rule:
            if trill is None:                                 # start from the lessons' trill rule
                trill = {j for j in range(nb) if mode == 'all' or (mode == 'repeat' and passno[j] == 2)
                         or (mode == 'first' and passno[j] == 1)}
            trill = (trill | set(idx)) if rule['trills'] else (trill - set(idx))
    extra = dict(rh_bar_vel=[float(x) for x in rh], lh_bar_vel=[float(x) for x in lh],
                 staccato_bars={h: sorted(v) for h, v in stacc.items()})
    if trill is not None: extra['trill_bars'] = sorted(trill)
    if any(artmap.values()): extra['art_bars'] = {h: [[j, a] for j, a in sorted(v.items())] for h, v in artmap.items()}
    for k in ('staccato_art', 'last_bar_art', 'vel_floor'):
        if k in shape: extra[k] = shape[k]
    return extra

def render(name, music, R, shape=None):
    out = abspath(os.path.join(music, f'k265_{name}.mp3'))
    sp = humanize.settings_path(out)
    humanize.check_new(out)                                   # the MP3 and its MIDI
    if os.path.exists(sp): sys.exit(f'{sp} exists; choose a new folder (nothing is overwritten)')
    os.makedirs(os.path.dirname(sp), exist_ok=True)
    pc, bpb, order, passno, form, bpm, bt, vel = plan(name, R)
    extra = apply_shape(shape, pc, order, passno, form, R) if shape else {}
    st = dict(R, timing=True, loudness=True)                  # timing: tempo map given; loudness: no echo
    _, echo = C.K.playback_order(pc['bars'])
    ps = C.score_stream(pc, order); mid = os.path.join(C.WORK, f'lessons_{name}.mid')
    H.perform(ps, mid, **perform_kwargs(pc, st, bt, vel, echo, extra))
    midi = humanize.render_version(mid, out)
    rec = dict(piece=name, title=pc['title'], mp3=os.path.basename(out), midi=os.path.relpath(midi, C.ROOT), made=datetime.date.today().isoformat(), reverb=humanize.DEFAULT_HALL,
               method='general lessons (lessons_render.py, ligoratti_lessons.json)', style=st, tempo_bpm=bpm,
               form_bar_of_each_score_bar=form, beat_times=[float(x) for x in bt], bar_vel=[float(x) for x in vel])
    if shape: rec.update(method=rec['method'] + ' + shape', shape=shape, **extra)
    with open(sp, 'w') as f: json.dump(rec, f, indent=1)
    print(f'{pc["title"]}: {pc["bpm"]} -> {bpm:.0f} bpm, {len(order)} bars played, {bt[-1]:.1f} s  ->  {os.path.basename(out)}  +  {os.path.relpath(midi, C.ROOT)}')
    return out, mid

if __name__ == '__main__':
    ap = argparse.ArgumentParser(); ap.add_argument('pieces', nargs='+'); ap.add_argument('--music', required=True)
    ap.add_argument('--rules', default=RULES); ap.add_argument('--shape'); a = ap.parse_args()
    R = load_rules(a.rules)
    names = list(C.D.PIECES) if a.pieces == ['all'] else a.pieces
    shape = None
    if a.shape:
        with open(a.shape if os.path.isabs(a.shape) else os.path.join(C.HERE, a.shape)) as f:
            shape = {k: v for k, v in json.load(f).items() if not k.startswith('_')}
        if names != [shape['piece']]: sys.exit(f"{a.shape} is for {shape['piece']} only")
        R.update(shape.get('rules_override', {}))
    for n in names: render(n, a.music, R, shape)
