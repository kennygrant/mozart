"""Expressive performance of a music21 score: phrase dynamics, rubato, articulation, jitter.
Writes a MIDI file whose timing/velocities are 'performed'; render_audio turns it into an MP3 with FluidSynth.
A new version is made with render_version, which keeps that MIDI in Midi/ next to the MP3 in Music/."""
import music21 as m, mido, random, math, subprocess, sys

def perform(score, out_mid, bpm=100, phrase_bars=8, beats_per_bar=2, echo_repeats=None, seed=7,
            gentle_start=False, tonic='C'):
    """echo_repeats: list of (start_bar, end_bar) ranges (1-based, in the *expanded* score) to play softer."""
    random.seed(seed)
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
            if n.duration.isGrace:          # grace notes just before the beat; a group is played in sequence
                grp = gr_groups[(pi, round(beat, 6))]; k = grp.index(id(n)); gd = 0.075 if bpm < 60 else 0.065
                t0 = t_of(beat) - (len(grp) - k) * gd
                for p in n.pitches:
                    v = int(max(26, min(115, (58 if melody else 38) + dyn_at(beat))))
                    events.append((max(0, t0), 1, p.midi, v)); events.append((t0 + gd, 0, p.midi, 0))
                continue
            ql = float(n.quarterLength)
            bar = int(beat // beats_per_bar)
            pos = (bar % phrase_bars) / phrase_bars
            on_beat = beat % beats_per_bar == 0
            if melody:
                vel = 60 + 12 * math.sin(math.pi * pos)              # phrase arch, starts soft
                if on_beat: vel += 4
            else:                                                     # accompaniment: soft, supportive
                vel = 40 + 6 * math.sin(math.pi * pos)
                vel += 3 if on_beat else -4                           # lighter off-beats
            if gentle_start and bar < 2:                              # opening fade-in (p, not hammered)
                vel *= 0.75 + 0.25 * (beat / (2 * beats_per_bar))
            if echo_repeats and any(s - 1 <= bar <= e - 1 for s, e in echo_repeats): vel -= 10
            vel += dyn_at(beat) * (1.0 if melody else 0.7)
            if bar >= nbars - 1: vel -= 4                            # gentle final chord
            stacc = any(isinstance(a, m.articulations.Staccato) for a in n.articulations)
            art = 0.5 if stacc else (0.92 if ql >= 2 else (0.95 if ql <= 0.25 else (0.82 if melody else 0.78)))
            if bar >= nbars - 1: art = 1.6                           # let the last note ring
            on = t_of(beat) + random.gauss(0, 0.007) - (0.008 if melody else 0)
            off = t_of(beat + ql * art)
            trill = any(isinstance(e, m.expressions.Trill) for e in n.expressions)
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
                    v = int(max(26, min(115, vel - (0 if j == 0 else random.uniform(3, 8)) + random.gauss(0, 2))))
                    events.append((max(0, t), 1, pj.midi, v)); events.append((t + d * 0.92, 0, pj.midi, 0))
                    t += d
                continue
            for p in n.pitches:
                v = int(max(26, min(115, vel + random.gauss(0, 3))))
                events.append((max(0, on), 1, p.midi, v))
                events.append((off, 0, p.midi, 0))
    events.sort(key=lambda e: (e[0], e[1]))
    # ---- write MIDI (tempo 120 => 2*ppq ticks per second) ----
    ppq = 960; tps = 2 * ppq
    mf = mido.MidiFile(ticks_per_beat=ppq); tr = mido.MidiTrack(); mf.tracks.append(tr)
    tr.append(mido.MetaMessage('set_tempo', tempo=500000))
    tr.append(mido.Message('program_change', program=0, time=0))
    tr.append(mido.Message('control_change', control=91, value=40, time=0))   # reverb send
    last = 0
    for t, on, pitch, v in events:
        tick = int(round(t * tps)); dt = tick - last; last = tick
        tr.append(mido.Message('note_on' if on else 'note_off', note=pitch, velocity=v, time=dt))
    mf.save(out_mid)

import os as _os
_REPO = _os.path.dirname(_os.path.dirname(_os.path.dirname(_os.path.abspath(__file__))))   # the repository
_ROOT = _os.path.join(_REPO, 'music', 'k265')   # this work's files: audio/, midi/, scores/, xml/
SOUNDFONT = _os.path.join(_REPO, 'soundfonts', 'GeneralUser-GS.sf2')   # GeneralUser GS v2.0.3, 'Grand Piano'; fetch it with scripts/get_soundfont.sh
FALLBACK_SF2 = '/usr/share/sounds/sf2/FluidR3_GM.sf2'
SR = 44100

# Reverb presets (RT60 in seconds for <500 Hz / 500 Hz-4 kHz / >4 kHz, pre-delay, IR length, early reflections,
# wet share, extra seconds appended so the tail isn't cut). 'hall' is the original sound (v3-v6).
HALLS = {
    'hall':        dict(rt60=(2.2, 1.8, 1.0), predelay=0.022, length=2.8, er=(0.012, 0.085), wet=0.28, tail=2.5),
    'concert':     dict(rt60=(3.0, 2.5, 1.4), predelay=0.032, length=4.0, er=(0.020, 0.120), wet=0.40, tail=3.5),
    'concert_big': dict(rt60=(3.6, 3.0, 1.7), predelay=0.040, length=5.0, er=(0.025, 0.150), wet=0.50, tail=4.5),
    'concert_wet': dict(rt60=(4.0, 3.4, 1.9), predelay=0.045, length=5.6, er=(0.025, 0.150), wet=0.64, tail=5.0),
}

DEFAULT_HALL = 'concert_big'   # reverb of all new renders (user, 27 Nov 2026); older settings without a `reverb` key mean 'hall'

def hall_ir(rt60=(2.2, 1.8, 1.0), predelay=0.022, length=2.8, seed=3, er=(0.012, 0.085)):
    """Synthetic stereo concert-hall impulse response: early reflections + a diffuse tail that decays
    faster in the highs (low/mid/high RT60 in seconds), like a real hall."""
    import numpy as np
    rng = np.random.default_rng(seed)
    n = int(length * SR); t = np.arange(n) / SR
    ir = np.zeros((2, n))
    f = np.fft.rfftfreq(n, 1 / SR)
    for ch in range(2):
        spec = np.fft.rfft(rng.standard_normal(n)); tail = np.zeros(n)
        for (lo, hi), rt in zip([(0, 500), (500, 4000), (4000, SR / 2)], rt60):
            s = spec.copy(); s[(f < lo) | (f >= hi)] = 0
            tail += np.fft.irfft(s, n) * np.exp(-6.91 * t / rt)
        ir[ch] = tail * np.clip((t - predelay) / 0.06, 0, 1) ** 2 * 0.6
        for k in range(10):                                   # early reflections, 12-85 ms
            d = predelay * 0.5 + rng.uniform(*er)
            ir[ch, int(d * SR)] += rng.uniform(0.25, 0.6) * (1 - k / 14) * rng.choice([-1, 1])
    ir[:, 0] = 0
    return (ir / np.abs(ir).max()).astype(np.float32)

# ---- new versions: the audio and the performed MIDI are kept together ----
def midi_path(audio):
    """Where the MIDI of an audio file is kept: audio/<x>.mp3 -> midi/<x>.mid.
    Audio written anywhere else gets its .mid beside it."""
    audio = _os.path.abspath(audio)
    rel = _os.path.relpath(audio, _os.path.join(_ROOT, 'audio'))
    if rel.split(_os.sep)[0] != _os.pardir: audio = _os.path.join(_ROOT, 'midi', rel)
    return _os.path.splitext(audio)[0] + '.mid'

def settings_path(audio):
    """Settings of a version live with its MIDI: Midi/<v>/settings/<name>.json."""
    d, f = _os.path.split(midi_path(audio))
    return _os.path.join(d, 'settings', _os.path.splitext(f)[0] + '.json')

def check_new(mp3):
    """Stop, before anything is written, unless mp3 is an .mp3 name and neither it nor its MIDI exists."""
    if not mp3.lower().endswith('.mp3'): sys.exit(f'{mp3}: audio is written as MP3; use an .mp3 file name')
    for p in (mp3, midi_path(mp3)):
        if _os.path.exists(p): sys.exit(f'{p} exists; choose a new version folder or file name (nothing is overwritten)')

def save_midi(mid, mp3):
    """Keep a copy of the performed MIDI that belongs to the audio file mp3; returns its path."""
    out = midi_path(mp3); _os.makedirs(_os.path.dirname(out), exist_ok=True)
    with open(mid, 'rb') as src, open(out, 'xb') as dst: dst.write(src.read())     # 'x': never overwrites
    return out

def render_version(mid, mp3, **kw):
    """Make one file of a new version: save its MIDI, then render its MP3. Never overwrites either."""
    check_new(mp3)
    _os.makedirs(_os.path.dirname(_os.path.abspath(mp3)), exist_ok=True)
    out = save_midi(mid, mp3)
    render_audio(mid, mp3, **kw)
    return out

def render_audio(mid, mp3, sf2=None, wet=None, hall=None, peak_db=-1.0, intermediates_dir=None):
    """Render a performed MIDI file to an MP3:
    FluidSynth with the GeneralUser GS grand piano (dry, its own reverb off) -> light tone EQ ->
    convolution hall reverb (see HALLS) -> peak level in dBFS (default -1).
    Intermediate WAVs are temporary unless an output directory is given.
    For a new version use render_version, which also keeps the MIDI."""
    import tempfile, numpy as np
    from contextlib import nullcontext
    hall = hall or DEFAULT_HALL; P = HALLS[hall]; wet = P['wet'] if wet is None else wet   # hall: a key of HALLS
    from pedalboard import Pedalboard, Convolution, HighpassFilter, LowShelfFilter, HighShelfFilter
    from pedalboard.io import AudioFile
    if not sf2 and not _os.path.exists(SOUNDFONT):
        print(f'WARNING: {SOUNDFONT} not found, falling back to FluidR3_GM (a different piano sound)')
    sf2 = sf2 or (SOUNDFONT if _os.path.exists(SOUNDFONT) else FALLBACK_SF2)
    if intermediates_dir is not None:
        _os.makedirs(intermediates_dir, exist_ok=True)
    work_dir = tempfile.TemporaryDirectory() if intermediates_dir is None else nullcontext(intermediates_dir)
    with work_dir as tmp:
        dry = _os.path.join(tmp, 'dry.wav')
        subprocess.run(["fluidsynth", "-ni", "-R", "0", "-C", "0", "-g", "0.8", "-r", str(SR),
                        "-F", dry, sf2, mid], check=True, capture_output=True)
        with AudioFile(dry) as f: audio = f.read(f.frames)
        tone = Pedalboard([HighpassFilter(cutoff_frequency_hz=30),
                           LowShelfFilter(cutoff_frequency_hz=220, gain_db=1.5, q=0.7),     # a little body
                           HighShelfFilter(cutoff_frequency_hz=9000, gain_db=-1.0, q=0.7)])  # tame the top slightly
        audio = tone(audio, SR)
        audio = np.concatenate([audio, np.zeros((audio.shape[0], int(P['tail'] * SR)), audio.dtype)], axis=1)  # room for the tail
        ir_path = _os.path.join(tmp, 'hall.wav')
        with AudioFile(ir_path, 'w', SR, 2) as f: f.write(hall_ir(P['rt60'], P['predelay'], P['length'], er=P['er']))
        hall = Pedalboard([Convolution(ir_path, mix=1.0)])(audio, SR)
        audio = (1 - wet) * audio + wet * hall
        audio = audio / (np.abs(audio).max() + 1e-9) * 10 ** (-1 / 20)                          # peak -1 dB
        env = np.abs(audio).max(0)
        start = int(np.argmax(env > 1e-3)); end = len(env) - int(np.argmax(env[::-1] > 1e-3))  # trim silence
        audio = audio[:, max(0, start - 200):min(len(env), end + int(0.3 * SR))]
        if peak_db != -1.0:
            audio *= 10 ** ((peak_db + 1) / 20)
        wav = _os.path.join(tmp, 'mix.wav')
        with AudioFile(wav, 'w', SR, audio.shape[0]) as f: f.write(audio.astype(np.float32))
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", wav, "-b:a", "192k", mp3], check=True)
