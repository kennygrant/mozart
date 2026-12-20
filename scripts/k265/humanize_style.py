"""humanize.perform() with extra STYLE options, for studying/transferring a reference performance.
Generated from Scripts/humanize.py (26 Nov 2026); with all options left at their defaults it behaves exactly like humanize.perform.
Audio rendering: use humanize.render_audio (imported below).

Expressive performance of a music21 score: phrase dynamics, rubato, articulation, jitter.
Writes a (temporary) MIDI file whose timing/velocities are 'performed'; render_audio turns it into an MP3 with FluidSynth."""
import music21 as m, mido, random, math, subprocess

def perform(score, out_mid, bpm=100, phrase_bars=8, beats_per_bar=2, echo_repeats=None, seed=7,
            gentle_start=False, tonic='C', beat_times=None, bar_vel=None, lh_vel=0, trills='all',
            repeat_ranges=None, rh_bar_vel=None, lh_bar_vel=None, staccato_bars=None, staccato_art=0.5,
            trill_bars=None, last_bar_art=1.6, vel_floor=26, art_bars=None, lh_triplet_swell=None,
            sixteenth_vel=None, separate_repeated_notes=False, art_long_notes=False,
            beat_warp=None, pedal_bars=None, extra_trills=None, fermata_holds=None,
            even_grace_bars=None, legato_pedal_bars=None,
            melody_vel=60, accompaniment_vel=40, phrase_swell=(12, 6), beat_accent=(4, 3, -4), echo_vel=-10,
            touch=None, timing_jitter=0.007, vel_jitter=3, melody_lead=0.008):
    """echo_repeats: list of (start_bar, end_bar) ranges (1-based, in the *expanded* score) to play softer.
    Style options (all optional; defaults give the original behaviour):
      beat_times   - seconds of every beat (len >= total beats + 1): a tempo map taken from a real performance
      bar_vel      - velocity offset per played bar (e.g. shaped toward a reference loudness curve)
      lh_vel       - velocity offset for the left hand (negative = lighter)
      trills       - 'all', 'repeat' (second passes only), 'first' (first passes only) or 'none':
                     trills are optional ornaments; a skipped trill is played as the plain written note
      repeat_ranges- (start_bar, end_bar) ranges of second passes, used by trills='repeat'/'first'
      rh_bar_vel / lh_bar_vel - extra velocity offset per played bar for one hand only
      staccato_bars - {'rh': [bars], 'lh': [bars]}: played bars (0-based) where that hand plays staccato
                     (notes from an eighth up to a dotted quarter, not trilled notes), length x staccato_art
      art_bars     - {'rh': [[bar, art], ...], 'lh': [...]}: note length (share of the written length) for notes shorter than a
                     half note in those played bars (0-based); short = staccato, ~1 = legato; not for trilled notes
      trill_bars   - played bars (0-based) where written trills are played; overrides `trills` when given
      last_bar_art - how long the notes of the last bar sound, as a multiple of their written length
      vel_floor    - softest velocity used (notes computed softer are raised to it)
      lh_triplet_swell - [first, last] velocity offsets across each left-hand eighth-note triplet
      sixteenth_vel - {'rh': {bar: offsets}, 'lh': {bar: offsets}} for written sixteenths.
                      Played bars are zero-based; offsets are indexed by sixteenth position.
      separate_repeated_notes - release a key before the next attack of the same pitch
      art_long_notes - apply art_bars to half notes and longer notes too
      beat_warp - optional timing offsets within each beat, in fractions of a beat
      pedal_bars - zero-based played bars with a brief sustain pedal
      legato_pedal_bars - of those, bars whose pedal is changed legato: held over the barline and lifted
                       just after the next downbeat (when the next bar is pedalled too), not 0.2 beat before it
      extra_trills - [played bar, beat within bar] positions for added right-hand trills
      fermata_holds - [absolute score beat, extra seconds] at written fermatas
      even_grace_bars - played bars where grace notes use the surrounding dynamics and
                        the preceding note releases before the grace group.
    The player's touch (a player file can set these; the defaults are the values this performer always had):
      melody_vel, accompaniment_vel - loudness of the right and left hand before shaping
      phrase_swell - (right, left): the rise and fall over a phrase
      beat_accent  - (right on the beat, left on the beat, left off the beat)
      echo_vel     - a second pass, when echo_repeats is given
      touch        - {"melody", "accompaniment", "long", "short"}: how long keys are held, as a share of the
                     written length (0.82, 0.78, 0.92 for half notes and longer, 0.95 for sixteenths and shorter)
      timing_jitter, vel_jitter - random unevenness of each note's start (seconds) and loudness
      melody_lead  - the right hand this much ahead of the left (seconds)"""
    random.seed(seed)
    artm = {h: {int(b): a for b, a in (art_bars or {}).get(h, [])} for h in ('rh', 'lh')}
    sixteenth_map = {
        hand: {int(bar): offsets for bar, offsets in (sixteenth_vel or {}).get(hand, {}).items()}
        for hand in ('rh', 'lh')
    }
    scale = m.scale.MajorScale(tonic)
    parts = score.parts
    nbars = len(parts[0].getElementsByClass('Measure'))
    total_beats = nbars * beats_per_bar
    # ---- tempo map: beat -> seconds, with phrase-end ritardando and final ritardando ----
    base = 60.0 / bpm
    def beat_len(b):
        bar = int(b // beats_per_bar)            # 0-based
        pos_in_phrase = (bar % phrase_bars) + (b % beats_per_bar) / beats_per_bar
        f = 1.0 + 0.03 * math.sin(math.pi * pos_in_phrase / phrase_bars)  # slight push mid-phrase
        f = 1.0 / f
        if pos_in_phrase > phrase_bars - 1.5:     # relax into each cadence
            f *= 1.0 + 0.10 * (pos_in_phrase - (phrase_bars - 1.5)) / 1.5
        if gentle_start and b < 2 * beats_per_bar:  # ease in: start ~15% slower, settle by bar 3
            f *= 1.0 + 0.15 * (1 - b / (2 * beats_per_bar)) ** 2
        if b > total_beats - 3:                   # final ritardando
            f *= 1.0 + 0.35 * (b - (total_beats - 3)) / 3
        return base * f
    grid = [0.0]
    step = 0.125
    b = 0.0
    while b < total_beats + 4:
        grid.append(grid[-1] + beat_len(b) * step); b += step
    def t_of(beat):
        i = int(beat / step); frac = beat / step - i
        return grid[i] + (grid[i + 1] - grid[i]) * frac
    if beat_times is not None:                    # tempo map from a real performance
        import numpy as _np
        _bt = _np.asarray(beat_times, float)
        def t_of(beat, _bt=_bt):
            if beat <= len(_bt) - 1: return float(_np.interp(beat, _np.arange(len(_bt)), _bt))
            return float(_bt[-1] + (beat - (len(_bt) - 1)) * (_bt[-1] - _bt[-2]))
    if beat_warp is not None:
        straight_time = t_of

        def t_of(beat):
            index = math.floor(beat)
            if 0 <= index < len(beat_warp):
                fraction = beat - index
                beat += beat_warp[index] * math.sin(math.pi * fraction)
            return straight_time(beat)
    if fermata_holds:
        unpaused_time = t_of

        def t_of(beat):
            return unpaused_time(beat) + sum(seconds for position, seconds in fermata_holds
                                             if beat + 1e-8 >= position)
    added_trills = {(int(bar), round(beat, 6)) for bar, beat in (extra_trills or ())}
    even_grace_bars = set(even_grace_bars or ())
    # ---- printed dynamics (from any part) ----
    DYN = {'pp': -10, 'p': 0, 'mp': 4, 'mf': 7, 'f': 12, 'ff': 16, 'sf': 12, 'fp': 0}
    dmarks = sorted((float(d.getOffsetInHierarchy(score)), DYN.get(d.value, 0))
                    for d in score.recurse().getElementsByClass(m.dynamics.Dynamic))
    def dyn_at(beat):
        v = 0
        for o, dv in dmarks:
            if o <= beat + 1e-6: v = dv
        return v
    # ---- note events ----
    events = []
    gr_groups = {}
    for pi, part in enumerate(parts):
        for n in part.flatten().notes:
            if n.duration.isGrace:
                gr_groups.setdefault((pi, round(float(n.getOffsetInHierarchy(part)), 6)), []).append(id(n))
    for pi, part in enumerate(parts):
        melody = pi == 0
        for n in part.flatten().notes:
            beat = float(n.getOffsetInHierarchy(part))
            bar = int(beat // beats_per_bar)
            if n.duration.isGrace:          # grace notes just before the beat; a group is played in sequence
                grp = gr_groups[(pi, round(beat, 6))]; k = grp.index(id(n)); gd = 0.075 if bpm < 60 else 0.065
                t0 = t_of(beat) - (len(grp) - k) * gd
                for p in n.pitches:
                    velocity = (58 if melody else 38) + dyn_at(beat)
                    if bar in even_grace_bars and bar_vel is not None:
                        velocity += bar_vel[bar]
                    v = int(max(vel_floor, min(115, velocity)))
                    events.append((max(0, t0), 1, p.midi, v)); events.append((t0 + gd, 0, p.midi, 0))
                continue
            ql = float(n.quarterLength)
            pos = (bar % phrase_bars) / phrase_bars
            on_beat = beat % beats_per_bar == 0
            if melody:
                vel = melody_vel + phrase_swell[0] * math.sin(math.pi * pos)      # phrase arch, starts soft
                if on_beat: vel += beat_accent[0]
            else:                                                     # accompaniment: soft, supportive
                vel = accompaniment_vel + phrase_swell[1] * math.sin(math.pi * pos)
                vel += beat_accent[1] if on_beat else beat_accent[2]  # lighter off-beats
            if gentle_start and bar < 2:                              # opening fade-in (p, not hammered)
                vel *= 0.75 + 0.25 * (beat / (2 * beats_per_bar))
            if echo_repeats and any(s - 1 <= bar <= e - 1 for s, e in echo_repeats): vel += echo_vel
            vel += dyn_at(beat) * (1.0 if melody else 0.7)
            if bar >= nbars - 1: vel -= 4                            # gentle final chord
            if bar_vel is not None and bar < len(bar_vel): vel += bar_vel[bar]
            if not melody: vel += lh_vel
            hv = rh_bar_vel if melody else lh_bar_vel
            if hv is not None and bar < len(hv): vel += hv[bar]
            offsets = sixteenth_map['rh' if melody else 'lh'].get(bar)
            if offsets is not None and abs(ql - 0.25) < 1e-6:
                position = round((beat - bar * beats_per_bar) * 4)
                if 0 <= position < len(offsets):
                    vel += offsets[position]
            if not melody and lh_triplet_swell is not None and abs(ql - 1 / 3) < 1e-6:
                first, last = lh_triplet_swell
                triplet_note = round(beat * 3) % 3
                vel += first + (last - first) * triplet_note / 2
            stacc = any(isinstance(a, m.articulations.Staccato) for a in n.articulations)
            hold = {'melody': 0.82, 'accompaniment': 0.78, 'long': 0.92, 'short': 0.95, **(touch or {})}
            art = 0.5 if stacc else (hold['long'] if ql >= 2 else (hold['short'] if ql <= 0.25 else
                                     (hold['melody'] if melody else hold['accompaniment'])))
            if staccato_bars and bar in staccato_bars.get('rh' if melody else 'lh', ()) and 0.5 <= ql < 2 \
               and not any(isinstance(e, m.expressions.Trill) for e in n.expressions):
                art = min(art, staccato_art)
            if (ql < 2 or art_long_notes) and bar in artm['rh' if melody else 'lh'] \
               and not any(isinstance(e, m.expressions.Trill) for e in n.expressions):
                art = artm['rh' if melody else 'lh'][bar]
            if bar >= nbars - 1: art = last_bar_art                  # let the last note ring
            on = t_of(beat) + random.gauss(0, timing_jitter) - (melody_lead if melody else 0)
            off = t_of(beat + ql * art)
            next_beat = beat + ql
            next_graces = gr_groups.get((pi, round(next_beat, 6)), ())
            if next_graces and int(next_beat // beats_per_bar) in even_grace_bars:
                grace_length = 0.075 if bpm < 60 else 0.065
                off = max(on + 0.01, min(off, t_of(next_beat) - len(next_graces) * grace_length))
            trill = any(isinstance(e, m.expressions.Trill) for e in n.expressions)
            if trill and trill_bars is not None: trill = bar in trill_bars
            elif trill and trills != 'all':
                second = bool(repeat_ranges) and any(s - 1 <= bar <= e - 1 for s, e in repeat_ranges)
                trill = (trills == 'repeat' and second) or (trills == 'first' and not second)
            if melody and (bar, round(beat - bar * beats_per_bar, 6)) in added_trills:
                trill = True
            if trill and len(n.pitches) == 1:
                # short classical trill: 2-3 upper/main alternations (varied), then the main note is held
                main = n.pitches[0]; upper = scale.nextPitch(main)
                reps = random.choice([1, 1, 2]); nd = random.uniform(0.045, 0.06)
                t_end = off
                seq = [upper, main] * reps
                t = on
                for j, pj in enumerate(seq):
                    last = j == len(seq) - 1
                    d = max(nd, t_end - t) if last else nd * random.uniform(0.9, 1.1)
                    v = int(max(vel_floor, min(115, vel - (0 if j == 0 else random.uniform(3, 8)) + random.gauss(0, 2))))
                    events.append((max(0, t), 1, pj.midi, v)); events.append((t + d * 0.92, 0, pj.midi, 0))
                    t += d
                continue
            for p in n.pitches:
                v = int(max(vel_floor, min(115, vel + random.gauss(0, vel_jitter))))
                events.append((max(0, on), 1, p.midi, v))
                events.append((off, 0, p.midi, 0))
    if separate_repeated_notes:
        # Events are appended in note-on/note-off pairs. Preserve overlaps between
        # different pitches, while keeping a late release from cutting a repeated key.
        next_attack = {}
        attacks = sorted(range(0, len(events), 2), key=lambda i: events[i][0], reverse=True)
        for i in attacks:
            onset, _, pitch, _ = events[i]
            following = next_attack.get(pitch)
            release, _, _, _ = events[i + 1]
            if following is not None and onset < following < release:
                events[i + 1] = (following, 0, pitch, 0)
            next_attack[pitch] = onset
    events.sort(key=lambda e: (e[0], e[1]))
    # ---- write MIDI (tempo 120 => 2*ppq ticks per second) ----
    ppq = 960; tps = 2 * ppq
    mf = mido.MidiFile(ticks_per_beat=ppq); tr = mido.MidiTrack(); mf.tracks.append(tr)
    tr.append(mido.MetaMessage('set_tempo', tempo=500000))
    tr.append(mido.Message('program_change', program=0, time=0))
    tr.append(mido.Message('control_change', control=91, value=40, time=0))   # reverb send
    last = 0
    messages = [(t, on, mido.Message('note_on' if on else 'note_off', note=pitch, velocity=v))
                for t, on, pitch, v in events]
    legato_pedal = set(legato_pedal_bars or ()); pedalled = set(pedal_bars or ())
    for bar in pedal_bars or ():
        lift = beats_per_bar + 0.02 if bar in legato_pedal and bar + 1 in pedalled else beats_per_bar - 0.20
        for beat, value in ((0.07, 127), (lift, 0)):
            messages.append((t_of(bar * beats_per_bar + beat), 0,
                             mido.Message('control_change', control=64, value=value)))
    if pedal_bars:
        messages.sort(key=lambda event: (event[0], event[1]))
    for t, _, message in messages:
        tick = int(round(t * tps)); dt = tick - last; last = tick
        tr.append(message.copy(time=dt))
    mf.save(out_mid)


import os, sys
sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
from humanize import render_audio  # noqa: E402,F401  (GeneralUser piano + hall reverb)
