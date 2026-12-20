"""Mozart K.265 - Thema and all twelve variations transcribed from the user's Neue Mozart-Ausgabe score (pp. 49-57).
Notation: see k265_build.py."""
def L(s):   # a bar of 16ths
    return ' '.join(p + '/16' for p in s.split())
def B(rh, lh, *flags): return {'rh': rh, 'lh': lh, 'flags': set(flags)}

# ---- Thema (p. 49) ----
_th = {
 1: ("C5/4 C5/4", "C3/4 C4/4"), 2: ("G5/4 G5/4", "E4/4 C4/4"), 3: ("A5/4 A5/4", "F4/4 C4/4"),
 4: ("G5/4 G5/4", "E4/4 C4/4"), 5: ("F5/4 F5/4", "D4/4 B3/4"), 6: ("E5/4 E5/4", "C4/4 A3/4"),
 7: ("D5/4 D5/8.~ E5/16", "F3/4 G3/4"), 8: ("C5/2", "C3/2"),
}
THEMA = dict(name='k265_thema', title='Thema', bpm=100, gentle_start=True, bars=
 [B(*_th[i]) for i in range(1, 8)] + [B(*_th[8], 're')] + [
 B("G5/4 G5/4", "E4/4 G3/4", 'rs'), B("F5/4 F5/4", "D4/4 G3/4"), B("E5/4 E5/4", "C4/4 G3/4"),
 B("D5/4 D5/4", "B3/4 G3/4"), B("G5/4 G5/4", "E4/4 G3/4"), B("F5/4 F5/4", "D4/4 G3/4"),
 B("E5/4 E5/8.~ F5/16", "C4/4 C4/8. D4/16"), B("E5/4 D5/4", "C4/4 B3/4 | G3/2"),
] + [B(*_th[i]) for i in range(1, 8)] + [B("C5/2^", "C3/2^", 're')])

# ---- Variation I (p. 49) ----
_v1 = {
 1: (L("D5 C5 B4 C5 B4 C5 B4 C5"), "C3/4 C4/4"),
 2: (L("A5 G5 F#5 G5 F#5 G5 F#5 G5"), "E4/4 C4/4"),
 3: (L("G#5 A5 C6 B5 D6 C6 B5 A5"), "F4/4 C4/4"),
 4: (L("A5 G5 E6 D6 C6 B5 A5 G5"), "C4+E4/4 r/8. C#4/16"),
 5: (L("G5 F5 D6 C6 B5 A5 G5 F5"), "D4/4 r/8. B3/16"),
 6: (L("F5 E5 C6 B5 A5 G5 F5 E5"), "C4/4 r/8. A3/16"),
 7: ("D5/8 A5/8 G5/8 B4/8", "F3/4 G3/4"),
}
VAR1 = dict(name='k265_var1', title='Variation I', bpm=96, bars=
 [B(*_v1[i]) for i in range(1, 8)] + [
 B("C5/4 r/4", "C4/8 G3/8 E3/8 G3/8", 'e1', 're'),
 B("C5/4 r/4", "C4/4 C3/4", 'e2'),
 B(L("A5 G5 F#5 G5 F#5 G5 A5 G5"), "E4/4 G3/4", 'rs'),
 B(L("G5 F5 E5 F5 E5 F5 G5 F5"), "D4/4 G3/4"),
 B(L("F5 E5 D#5 E5 D#5 E5 F5 E5"), "C4/4 G3/4"),
 B(L("E5 D5 C#5 D5 C#5 D5 E5 D5"), "F4/4 G3/4"),
 B(L("A5 G5 F#5 G5 E6 C6 A5 G5"), "G3+E4/2"),
 B(L("G5 F5 E5 F5 D6 B5 G5 F5"), "G3+D4/2"),
 B(L("F5 E5 D#5 E5 C6 G5 F5 E5"), "G3+C4/4 r/8. C4/16"),
 B("G5/8. E5/16 D5/4", "E4/8. C4/16 B3/4 | G3/2"),
] + [B(*_v1[i]) for i in range(1, 8)] + [B("C5/4 r/4", "C4/4 C3/4", 're')])

VAR2 = dict(name='k265_var2', title='Variation II', bpm=92, bars=[
 B("!f C5/4 C5/4", L("C3 C4 B3 C4 D4 C4 B3 C4")),
 B("G5/4 G5/4_ | C5/4 C5/4_", L("E3 C4 B3 C4 D4 C4 B3 C4")),
 B("A5/2 | G5/4 F5/4_ | C5/2_", L("F3 C4 B3 C4 D4 C4 B3 C4")),
 B("G5/2 | F5/4 E5/4_ | C5/2_", L("C3 C4 B3 C4 D4 C4 B3 C4")),
 B("F5/4 F5/4 | E5/4 D5/4_ | C5/4 G4/4_", L("A2 A3 G#3 A3 B2 B3 A#3 B3")),
 B("E5/4 E5/4 | D5/4 C5/4_ | G4/4 A4/4_", L("C3 C4 B3 C4 A2 A3 G#3 A3")),
 B("D5/4 D5/4 | C5/4 B4/4 | A4/4 G4/8. F4/16", L("F2 F3 E3 F3 G2 G3 F#3 G3")),
 B("C5+G4+E4/4 r/4", "C2/4 C3/4", 're'),
 B("G5/4 G5/4 | C5/4 C5/4_", L("G3 E4 D#4 E4 F4 E4 D4 E4"), 'rs'),
 B("F5/4 F5/4 | C5/4 B4/4", L("G3 D4 C#4 D4 E4 D4 C4 D4")),
 B("E5/8.~ D5/16 E5/8. F5/16 | C5/8. x/16 x/4", L("G3 G4 F#4 G4 A4 G4 F4 G4")),
 B("E5/4 D5/4 | B4/2", L("G3 F4 E4 F4 G4 F4 E4 F4")),
 B("G5/4 G5/4 | C5/4 C5/4_", L("G3 E4 D#4 E4 F4 E4 D4 E4")),
 B("F5/4 F5/4 | C5/4 B4/4", L("G3 D4 C#4 D4 E4 D4 C4 D4")),
 B("E5/8.~ D5/16 E5/8. F5/16 | G4/8. x/16 x/4", L("G3 C4 B3 C4 D4 C4 B3 C4")),
 B("E5/4 D5/4 | G4/2", L("G3 B3 A#3 B3 C4 B3 A3 B3")),
 B("C5+G4+E4/4 C5/8.~ B4/32 C5/32", L("C3 C4 B3 C4 D4 C4 B3 C4")),
 B("G5/4 G5/4_ | x/4 C5/4_", L("E3 C4 B3 C4 D4 C4 B3 C4")),
 B("A5/4 A5/4 | G5/4 F5/4_ | C5/4 C5/4_", L("F3 C4 B3 C4 D4 C4 B3 C4")),
 B("G5/4 G5/4 | F5/4 E5/4 | C5/4 Bb4/4", L("C3 C4 B3 C4 C#3 C#4 B3 C#4")),
 B("F#5/4 F5/4 | E5/4 D5/4 | A4/4 Ab4/4", L("D3 D4 C#4 D4 B2 B3 A#3 B3")),
 B("E5/4 E5/4 | D5/4 C5/4_ | G4/4 A4/4_", L("C3 C4 B3 C4 A2 A3 G#3 A3")),
 B("D5/4 D5/4 | C5/4 B4/4 | A4/4 G4/8. F4/16", L("F2 F3 E3 F3 G2 G3 F#3 G3")),
 B("C5+G4+E4/4 r/4^", "C2/4 C3/4", 're'),
])

def T(s):   # a bar of triplet eighths (with optional mods attached, e.g. 'E5~')
    return ' '.join((p[:-1] + '/8t' + p[-1]) if p[-1] in '~^' else p + '/8t' for p in s.split())
_v3 = {
 1: (T("C4 E4 G4 C5 E5 G5"), "C2/4 C3/4"),
 2: (T("C6 G5 F5 E5~ D5 C5"), "C4/2 | E3/4 C3/4"),
 3: (T("A5~ G#5 A5 C6 B5 A5"), "C4/2 | F3/4 C3/4"),
 4: (T("A5 F#5 G5 G5 C6 E6"), "C4/2 | E3/4 C3/4"),
 5: (T("E6 F5 F5 F5 B5 D6"), "A3+C4/4 B3+D4/4"),
 6: (T("D6 E5 E5 E5 A5 C6"), "C4+E4/4 A3+C4/4"),
 7: (T("C6 D5 A5 A5 G5 B4"), "F3+A3/4 G3+B3+F4/4"),
 8: ("C5/4~ r/4", "C4/8t G3/8t E3/8t C3/4"),
}
VAR3 = dict(name='k265_var3', title='Variation III', bpm=84, bars=[B(*_v3[i]) for i in range(1, 8)] + [
 B(*_v3[8], 're'),
 B(T("G5~ F#5 G5 E6 C6 G5"), "E4/4 C4/4 | G3/2", 'rs'),
 B(T("G5 E5 F5 D6 B5 F5"), "D4/4 B3/4 | G3/2"),
 B(T("F5 D#5 E5 C6 G5 E5"), "C4/4 E4/4 | G3/2"),
 B(T("E5 C#5 D5 F5 D5 B4"), "F4/2 | G3/2"),
 B(T("G5~ F#5 G5 E6 C#6 G5"), "E4/4 C#4/4 | G3/2"),
 B(T("G5 E5 F5 D6 B5 F5"), "D4/4 B3/4 | G3/2"),
 B(T("F5 D#5 E5 C6 A5 E5"), "G3+C4/4 F#3+A3+C4/4"),
 B("G5/8. E5/16 D5/4", "E4/8. C4/16 B3/4 | G3/2"),
] + [B(*_v3[i]) for i in range(1, 8)] + [B("C5/4~ r/4^", _v3[8][1], 're')])

_v4 = {
 1: ("E4+G4+C5/4 C5/4", T("C2 E2 G2 C3 E3 C3")),
 2: ("C5+E5+G5/4 G5/4_", T("C2 E2 G2 C3 E3 C3")),
 3: ("A5/2 | G5/4 F5/4_ | C5/2", T("C2 F2 A2 C3 F3 C3")),
 4: ("G5/2 | F5/4 E5/4_ | C5/2", T("C2 E2 G2 C3 E3 C3")),
 5: ("F5/4 F5/4 | E5/4 D5/4_ | C5/4 G4/4", T("A1 G#2 A2 B1 A#2 B2")),
 6: ("E5/4 E5/4 | D5/4 C5/4_ | G4/4 A4/4_", T("C2 B2 C3 A1 G#2 A2")),
 7: ("D5/4 D5/4 | C5/4 B4/4 | A4/4 F4/4", T("F1 E2 F2 G1 F#2 G2")),
 8: ("E4+G4+C5/4 r/4", "C2/8t E2/8t G2/8t C3/4"),
}
_v4b = {
 9:  ("G5/4 G5/4 | E5/4 E5/4_", T("G2 C3 E3 G3 C4 E4")),
 10: ("F5/2 | E5/4 D5/4_", T("G4 F#4 G4 G3 A3 B3")),
 11: ("E5/4 E5/8. A5/16 | D5/4 C5/4", T("C4 B3 C4 C3 E3 F3")),
 12: ("E5/4 D5/8t E5/8t F5/8t | C5/4 B4/4", T("G3 F#3 G3") + " G2/4"),
}
VAR4 = dict(name='k265_var4', title='Variation IV', bpm=92, bars=
 [B(*_v4[i]) for i in range(1, 8)] + [B(*_v4[8], 're')] +
 [B(*_v4b[9], 'rs')] + [B(*_v4b[i]) for i in (10, 11, 12)] +
 [B(*_v4b[i]) for i in (9, 10, 11)] +
 [B("E5/4 D5/8t F5/8t D5/8t | C5/4 B4/4", _v4b[12][1])] +
 [B(*_v4[i]) for i in range(1, 8)] + [B("E4+G4+C5/4 r/4^", _v4[8][1], 're')])

_v5 = {
 1: ("C5/4 r/8 C5/8", "r/8 C4/8 E4/4"),
 2: ("G5/4 r/8 G5/8", "r/8 E4/8 C4/4"),
 3: ("A5/4 r/8 A5/8", "r/8 F4/8 C4/4"),
 4: ("G5/4 r/8 E5+G5/8", "r/8 E4/8 C4/4"),
 5: ("r/8 E5+F5/8 r/8 D5+F5/8", "D4/8 r/8 B3/8 r/8"),
 6: ("r/8 D5+E5/8 r/8 C5+E5/8", "C4/8 r/8 A3/8 r/8"),
 7: ("r/8 C5+D5/8 r/8 B4+D5/8", "F3/8 r/8 G3/8 r/8"),
 8: ("C5/4 r/4", "r/8 C4/8 C3/4"),
}
VAR5 = dict(name='k265_var5', title='Variation V', bpm=96, bars=
 [B(*_v5[i]) for i in range(1, 8)] + [B(*_v5[8], 're')] + [
 B("G5/4 r/8 G5/8", "r/8 E4/8 G3/4", 'rs'),
 B("F#5/4 r/8 F5/8", "r/8 D4/8 G3/4"),
 B("E5/4 r/8 Eb5/8", "r/8 C4/8 G3/4"),
 B("D5/4 r/8 G4/8", "r/8 B3/8 G3/4"),
 B("G5/4 r/8 G5/16 F#5/16", "r/8 E4/8 G3/4"),
 B("F5/4 r/8 F5/16 E5/16", "r/8 D4/8 G3/4"),
 B("Eb5/4 r/8 F#5/16 G5/16", "r/8 C4/8 G3/4"),
 B("D5/4 r/8 F5/16 D5/16", "r/8 B3/8 G3/4"),
 B("C5/4 r/8 C5/16 E5/16", "r/8 C3/16 E3/16 G3/4"),
 B("G5/4 r/8 G5/16 E5/16", "r/8 C4/16 E4/16 G4/4"),
 B("A5/4 r/8 A5/16 C6/16", "r/8 F4/16 A4/16 C4/4"),
 B("G5/4 r/8 E5/16 G5/16", "r/8 E4/16 G4/16 C4/4"),
 B("r/8 G5/16 F#5/16 r/8 D5/16 F5/16", "D4/8 r/8 B3/8 r/8"),
 B("r/8 F5/16 E5/16 r/8 G5/16 E5/16", "C4/8 r/8 E3/8 r/8"),
 B("r/8 C#5/16 D5/16 r/8 F5/16 D5/16", "F3/8 r/8 G3/8 r/8"),
 B("r/8 B4/16 C5/16 r/4^", "C4/8 r/8 C3/8 r/8", 're'),
])

def E(ch1, ch2):   # two staccato-like eighth chords separated by eighth rests
    return f"{ch1}/8 r/8 {ch2}/8 r/8"
_v6 = {
 1: (E("E4+G4+C5", "E4+G4+C5"), L("C3 B2 C3 B2 C3 B2 C3 B2")),
 2: (E("C5+E5+G5", "C5+E5+G5"), L("C3 B2 C3 B2 C3 D3 E3 C3")),
 3: (E("C5+G5+A5", "C5+F5+A5"), L("F3 E3 F3 E3 F3 G3 A3 B3")),
 4: (E("C5+F5+G5", "C5+E5+G5"), L("C4 B3 C4 B3 C4 D4 E4 C4")),
 5: (E("A4+E5+F5", "G4+D5+F5"), L("D4 C#4 D4 C4 B3 A3 B3 G3")),
 6: (E("G4+D5+E5", "A4+C5+E5"), L("C4 B3 C4 B3 A3 G#3 A3 G3")),
 7: (E("F4+A4+D5", "D4+F4+B4"), L("F3 E3 F3 D3 G3 F#3 G3 G2")),
 8: ("E4+G4+C5/4 r/4", L("C3 G2 E2 G2") + " C2/4"),
}
VAR6 = dict(name='k265_var6', title='Variation VI', bpm=92, bars=
 [B(*_v6[i]) for i in range(1, 8)] + [B(*_v6[8], 're')] + [
 B("x/2", L("G3 F#3 G3 F#3 G3 F#3 G3 F#3") + " | G2+E3/4 G2+E3/4", 'rs'),
 B("x/2", L("G3 F#3 G3 F#3 G3 A3 B3 G3") + " | G2+D3+F3/4 G2+D3+F3/4"),
 B(L("C4 B3 C4 D4 E4 D4 E4 F#4"), "G2+C3+E3/4 G2+C3+E3/4"),
 B(L("G4 F#4 G4 F#4 G4 F#4 G4 F#4"), "G2+B2+D3/4 G2+B2+D3/4"),
 B(L("G4 F#4 G4 F#4 G4 F#4 G4 F#4"), "G2+E3+G3/4 G2+E3+G3/4"),
 B(L("G4 F#4 G4 F#4 G4 A4 B4 G4"), "G2+D3+F3/4 G2+D3+F3/4"),
 B(L("C5 B4 C5 D5 E5 D5 E5 F#5"), "G2+C3+E3/4 G2+C3+E3/4"),
 B(L("G5 A5 F5 G5 E5 F5 D5 E5"), "G2+B2+D3/4 r/4"),
 B(E("C5", "E4+G4+C5"), _v6[1][1]),
] + [B(*_v6[i]) for i in range(2, 8)] + [B("E4+G4+C5/4 r/4^", _v6[8][1], 're')])

_v7 = {
 1: ("C4/8 D4/16 E4/16 " + L("F4 G4 A4 B4"), "C2+C3/2"),
 2: (L("C5 D5 E5 F5 G5 A5 B5 C6"), "E3/4 C3/4"),
 3: (L("B5 A5 G#5 A5 D6 C6 B5 A5"), "F3/4 C3/4"),
 4: (L("A5 G5 F#5 G5") + " r/16 " + L("G5 E6 G5"), "E3/4 C3+C4/4"),
 5: ("r/16 " + L("F5 E6 F5") + " r/16 " + L("F5 D6 F5"), "A2+A3/4 B2+B3/4"),
 6: ("r/16 " + L("E5 D6 E5") + " r/16 " + L("E5 C6 E5"), "G#2+G#3/4 A2+A3/4"),
 7: ("r/16 " + L("D5 C6 D5") + " r/16 " + L("D5 B5 D5"), "F2+F3/4 G2+G3/4"),
 8: ("E5+G5+C6/4 r/4", "C2+C3/4 r/4"),
}
_v7b = {
 9:  (L("G5 C6 E6 D6 C6 B5 A5 G5"), "C4/2 | G3/2"),
 10: (L("F5 E5 D5 C5 B4 A4 G4 F4"), "D4/2 | G3/2"),
 11: ("E4/8 E5/8 F5/8 F#5/8", "C4/2 | G3/2"),
 12: ("G5/8. E5/16 D5/8 r/8", "G3+B3/2"),
}
VAR7 = dict(name='k265_var7', title='Variation VII', bpm=88, bars=
 [B(*_v7[i]) for i in range(1, 8)] + [B(*_v7[8], 're')] +
 [B(*_v7b[9], 'rs')] + [B(*_v7b[i]) for i in (10, 11, 12, 9, 10, 11, 12)] +
 [B(*_v7[i]) for i in range(1, 8)] + [B("E5+G5+C6/4 r/4^", _v7[8][1], 're')])

def C(bar, **cl):  # attach clef changes, e.g. C(B(...), lh='treble')
    bar['clef'] = cl; return bar
_v8 = {
 5: ("F5/2 | Eb5/4 D5/4_ | G4/2", "G3/8 A3/8 B3/8 G3/8"),
 6: ("Eb5/2 | D5/4 C5/4_ | G4/4 x/4", "C4/8 G3/8 Ab3/8 Eb3/8"),
 7: ("D5/2 | C5/4 B4/4", "F3/8 D3/8 G3/8 G2/8"),
}
VAR8 = dict(name='k265_var8', title='Variation VIII', bpm=80, ks=-3, bars=[
 B("C5/8 D5/8 Eb5/8 F5/8", "r/2"),
 B("G5/4 G5/4_", "r/2"),
 C(B("Ab5/2 | G5/4 F5/4_", "F4/8 G4/8 Ab4/8 Bb4/8"), lh='treble'),
 B("G5/2 | F5/4 Eb5/4_", "C5/4 C5/4"),
 C(B(*_v8[5]), lh='bass'), B(*_v8[6]), B(*_v8[7]),
 B("C5/4 r/4", "C3/4 C2/4", 're'),
 B("r/8 G5/8 Ab5/8 G5/8 | G4/2", "G2+G3/2_", 'rs'),
 B("F#5/4 F5/4 | A4/4 B4/4", "G2+G3/2_"),
 B("E5/4 Eb5/4 | C5/8 G4/8 Ab4/8 G4/8", "G2+G3/2"),
 B("Eb5/4 D5/4_ | F#4/4 F4/4", "A3/4 B3/4 | G3/2"),
 B("D5/4 C5/4_ | E4/4 Eb4/4_", "C4/8 G3/8 Ab3/8 G3/8 | r/8 G2/8 Ab2/8 G2/8"),
 B("C5/4 Bb4/4 | A4/4 A4/4 | Eb4/4 D4/4", "F#2+F#3/4 F2+F3/4"),
 B("C5/8 C5/8 D5/8 Eb5/8 | G4/2", "E2+E3/4 Eb2+Eb3/4"),
 B("G5/8 F5/8 Eb5/8 D5/8 | G4/2", "D2+D3/4 G1+G2/4"),
 B("C5/8 D5/8 Eb5/8 F5/8", "C2+C3/4 r/4"),
 B("F#5/8 G5/16 r/16 F#5/8 G5/16 r/16", "r/2"),
 C(B("Ab5/2 | G5/4 F5/4_", "F4/8 G4/8 Ab4/8 Bb4/8"), lh='treble'),
 B("G5/2 | F5/4 Eb5/4_", "B4/8 C5/16 r/16 B4/8 C5/16 r/16"),
 C(B(*_v8[5]), lh='bass'), B(*_v8[6]), B(*_v8[7]),
 B("C5/4 r/4^", "C3/4 C2/4", 're'),
])

VAR9 = dict(name='k265_var9', title='Variation IX', bpm=92, bars=[
 B("C5/4 C5/4", "r/2"),
 B("G5/4 G5/4_", "r/2"),
 C(B("A5/2 | G5/4 F5/4_", "F4/4 F4/4"), lh='treble'),
 B("G5/2 | F5/4 E5/4_", "C5/4 C5/4"),
 C(B("F5/2 | E5/4 D5/4_", "G3/4 G3/4"), lh='bass'),
 B("E5/4. C5/8 | D5/4 C5/8 r/8", "C4/4 C4/4"),
 B("C5/8 B4/8 A4/8 B4/8 | D4+F4/2", "G1+G2/4 G1+G2/4"),
 B("E4+G4+C5/4 r/4", "C2+C3/4 r/4", 're'),
 B("G5/4 G5/4", "r/2", 'rs'),
 B("F5/4 F5/4", "r/2"),
 C(B("E5/4 E5/8. F5/16", "G4+C5/4 G4+C5/4"), lh='treble'),
 B("E5/4 D5/4", "F4+B4/4 F4+B4/4"),
 C(B("C5/4 C5/4_ | G4/2_", "G3+E4/4 G3+E4/4"), lh='bass'),
 B("C5/8 B4/8 A4/8 B4/8 | G4/2", "F3+D4/4 F3+D4/4"),
 B("C5/8 C5/8 D5/8 E5/8 | G4/2_", "G2+E3/4 G2+E3/4"),
 B("F5/8 G5/8 A5/8 B5/8 | G4/4 r/4", "F2+D3/4 F2+D3/4"),
 B("C6/4 C6/4", "E2+C3/4 r/4"),
 B("G5/4 G5/4", "r/2"),
 B("F5+A5/4 F5+A5/4", "r/2"),
 B("C5+G5/4 C5+E5/8. G5/16", "r/2"),
 B("B4+F5/4 B4+D5/8. F5/16", "G4/4 G4/4"),
 B("C5+E5/4 E4+G4+C5/4", "C4/4 C4/4"),
 B("C5/8 B4/8 A4/8 B4/8 | D4+F4/2", "G2+G3/4 G2+G3/4"),
 B("E4+G4+C5/4 r/4^", "C2+C3/4 r/4", 're'),
])

def Q(a, b):   # one beat of the Var. X figure: 16th rest, a, b, a
    return f"r/16 {a}/16 {b}/16 {a}/16"
def M(p):      # melody 16th on the 2nd sixteenth of a beat
    return f"x/16 {p}/16 x/8"
_v10 = {
 1: (f"x/4 C5/4 | {Q('E4','C5')} {Q('E4','G4')}", "C2+C3/4 x/4"),
 2: (f"G5/4 G5/4 | {Q('E4','C5')} {Q('E4','C5')}", "x/2"),
 3: (f"A5/4 A5/4 | {Q('F4','C5')} {Q('F4','C5')}", "x/2"),
 4: (f"G5/4 {M('G5')} | {Q('E4','C5')} {Q('Bb4','E5')}", "x/4 C#3+C#4/4"),
 5: (f"{M('F#5')} {M('F5')} | {Q('A4','D5')} {Q('Ab4','D5')}", "D3+D4/4 B2+B3/4"),
 6: (f"{M('E5')} {M('Eb5')} | {Q('G4','C5')} {Q('A4','C5')}", "C3+C4/4 F#2+F#3/4"),
 7: (f"{M('D5')} {M('D5')} | {Q('G4','C5')} {Q('F4','B4')}", "G2+G3/4 G2/4"),
}
VAR10 = dict(name='k265_var10', title='Variation X', bpm=88, bars=
 [B(*_v10[i]) for i in range(1, 8)] + [B("E4+G4+C5/4 r/4", "C3/4 C2/4", 're')] + [
 B(f"x/4 G5/4 | {Q('E4','C5')} {Q('E4','C5')}", "G1+G2/4 x/4", 'rs'),
 B(f"F#5/4 F5/4 | {Q('D4','C5')} {Q('D4','B4')}", "x/2"),
 B(f"E5/4 {M('Eb5')} | {Q('C4','C5')} {Q('G4','C5')}", "x/4 G2+G3/4"),
 B(f"{M('D5')} {M('D5')} | {Q('A4','C5')} {Q('Ab4','B4')}", "F#2+F#3/4 F2+F3/4"),
 B(f"{M('E5')} {M('G5')} | {Q('G4','C5')} {Q('G4','C#5')}", "E2+E3/4 Eb2+Eb3/4"),
 B(f"{M('F#5')} {M('F5')} | {Q('A4','D5')} {Q('Ab4','D5')}", "D2+D3/4 B1+B2/4"),
 B(f"{M('E5')} {M('Eb5')} | {Q('G4','C5')} {Q('A4','C5')}", "C2+C3/4 F#1+F#2/4"),
 B("D5/16 C5/16 B4/16 A4/16 G4/16 F4/16 E4/16 D4/16 | B4/8 x/8 x/4", "G1+G2/4 r/4"),
] + [B(*_v10[i]) for i in range(1, 8)] + [B("E4+G4+C5/4 r/4^", "C3/4 C2/4", 're')])

def S(bass, ch):   # Var. XI LH beat: bass 16th + three repeated chord 16ths
    return f"{bass}/16 " + ' '.join([f"{ch}/16"] * 3)
_v11 = {
 1: ("C5/8. G4/16 E5/8. C5/16", "r/2"),
 2: ("G5/8 G5/4 G5/8", "C4/8. G3/16 E4/8. C4/16"),
 3: ("!fp C5+G5+A5/8 C5+F5+A5/4 C5+F5+A5/8", "F2+F3/8. C3/16 A3/8. F3/16"),
 4: ("!fp C5+F5+G5/8 C5+E5+G5/4 C5+E5+G5/8", "C3/8. G2/16 E3/8. C3/16"),
 5: ("G5/16 F5/16 F5/8~ r/16 E6/16g D6/16 C6/16g B5/16 A5/16g G5/16", "A3+C4+F4/8 r/8 B3+D4+F4+G4/8 r/8"),
 6: ("F5/16. D#5/32 E5/8 r/16 A5/16g G5/16 F5/16g E5/16 D5/16g C5/16", "C4+E4+G4/8 r/8 E3+G3+C4/8 r/8"),
 7: ("B4/16. A4/32 G5/32g F5/16 E5/32 D5/32 C5/8 B4/8", "D4/4 E4/8 D4/8 | F3/4 G3/4"),
}
VAR11 = dict(name='k265_var11', title='Variation XI (Adagio)', bpm=40, bars=
 [B(*_v11[i]) for i in range(1, 8)] + [B("F4+G4+B4+D5/4 E4+G4+C5/8 r/8", "C4/8 G3/8 C3/8 r/8", 're')] + [
 B("G5/8. A5/32 B5/32 C6/16 B5/16 A5/16 G5/16", S('G3', 'C4+E4') + ' ' + S('G3', 'C4+E4'), 'rs'),
 B("G5/16. F5/32 r/32 E5/32. D5/64 r/32 C5/8 B4/16 r/16", S('G3', 'D4+F4') + ' ' + S('G3', 'D4+F4')),
 B("C5/8. D5/32g C5/32g B4/32g C5/32g D5/16 E5/8. F5/32g E5/32g D5/32g E5/32g G5/16g F5/16",
   "E4+G4/8. B3+G4/16 C4+G4/8. F3+D4/16"),
 B("E5/8. F5/32 E5/32 D5/16 E5/16 F5/16 F#5/16", "C4+G3/4 B3+G3/8 r/8"),
 B("G5/8. A5/32 B5/32 C6/32 D6/32 E6/32 D6/32 C6/32 B5/32 A5/32 G5/32", S('G3', 'E4+G4') + ' ' + S('G3', 'E4+G4')),
 B(' '.join(p + '/32' for p in "G5 F5 F6 E6 E6 D6 D6 C6 C6 B5 B5 A5 A5 G5 G5 F5".split()),
   S('G3', 'D4+F4') + ' ' + S('G3', 'B3+D4')),
 B("E5/16. C6/32 C6/8^ C6/32 D6/32 E6/32 D6/32 C6/16. F#5/32", "C4+E4/8 A3+C4+F#4/4 r/8"),
 B("A5/4 G5/8 r/32t^ A5/32t G5/32t F5/32t E5/32t D5/32t", "C4+G3/4 B3+G3/8 r/8"),
] + [B(*_v11[i]) for i in range(1, 8)] + [B("F4+G4+B4+D5/4 E4+G4+C5/8 r/8^", "C4/8 G3/8 C3/8 r/8", 're')])

def R(s):  # 16ths
    return ' '.join(p + '/16' for p in s.split())
def TR(a, b, c):  # trilled dotted eighth + two 32nds
    return f"{a}/8.~ {b}/32 {c}/32"
_v12 = {
 1: (f"E4+G4+C5/4 r/4 {TR('C5','B4','C5')}", R("C2 C3 B2 C3 D3 C3 B2 C3 D3 C3 B2 C3")),
 2: (f"G5/4 r/4 {TR('C5','B4','C5')}", R("E2 C3 B2 C3 D3 C3 B2 C3 D3 C3 B2 C3")),
 3: ("C5+G5+A5/4 C5+F5+A5/4 C5+F5+A5/4", R("F2 C3 B2 C3 D3 C3 B2 C3 D3 C3 B2 C3")),
 4: (f"C5+E5+G5/4 r/4 {TR('G5','F#5','G5')}", R("C2 C3 B2 C3 D3 C3 B2 C3 C#2 C#3 B2 C#3")),
 5: (f"F#5/4 r/4 {TR('F5','E5','F5')}", R("D2 D3 C#3 D3 E3 D3 C#3 D3 B1 B2 A2 B2")),
 6: (f"E5/4 r/4 {TR('C5','B4','C5')}", R("C2 C3 B2 C3 D3 C3 B2 C3 A1 A2 G#2 A2")),
 7: ("D5/4 F5/4 D4+F4+B4/4", R("F1 F2 E2 F2 G2 F2 E2 F2 G1 G2 F#2 G2")),
}
VAR12 = dict(name='k265_var12', title='Variation XII (Allegro)', ts='3/4', bpm=138, beats_per_bar=3, bars=
 [B(*_v12[i]) for i in range(1, 8)] +
 [B("E4+G4+C5/4 r/4 r/4", R("C2 D2 E2 F2 G2 A2 B2 C3") + " C2/4", 're'),
  B(R("A5 G5 F#5 G5 F#5 G5 F#5 G5 F#5 G5 F#5 G5"), R("G3 E4 D#4 E4 D#4 E4 D#4 E4 D#4 E4 D#4 E4"), 'rs'),
  B(R("G5 F5 E5 F5 E5 F5 E5 F5 E5 F5 E5 F5"), R("G3 D4 C#4 D4 C#4 D4 C#4 D4 C#4 D4 C#4 D4")),
  B(R("F5 E5 D#5 E5 D#5 E5 D#5 E5 D#5 E5 D#5 E5"), R("G3 C4 B3 C4 B3 C4 B3 C4 B3 C4 B3 C4")),
  B(R("E5 D5 C#5 D5 C#5 D5 C#5 D5 C#5 D5 C#5 D5"), R("G3 F4 E4 F4 E4 F4 E4 F4 E4 F4 E4 F4")),
  B(R("A5 G5 F#5 G5 F#5 G5 F#5 G5 E6 G5 E6 G5"), R("G3 E4 D#4 E4 D#4 E4 D#4 E4 G3 E4 G3 E4")),
  B(R("G5 F5 E5 F5 E5 F5 E5 F5 D6 F5 D6 F5"), R("G3 D4 C#4 D4 C#4 D4 C#4 D4 G3 D4 G3 D4")),
  B(R("F5 E5 D#5 E5 D#5 E5 D#5 E5 C6 E5 C6 E5"), R("G3 C4 B3 C4 B3 C4 B3 C4 G3 C4 G3 C4")),
  B(R("E5 D5 C#5 D5 C#5 D5 C#5 D5 G5 B4 G5 B4"), R("G3 F4 E4 F4 E4 F4 E4 F4 G3 F4 G3 F4")),
  B(f"E4+G4+C5/4 r/4 {TR('C5','B4','C5')}", R("C3 C4 B3 C4 D4 C4 B3 C4 D4 C4 B3 C4")),
  B(f"G5/4 r/4 {TR('C5','B4','C5')}", R("E3 C4 B3 C4 D4 C4 B3 C4 D4 C4 B3 C4")),
  B("C5+G5+A5/4 C5+F5+A5/4 C5+F5+A5/4", R("F3 C4 B3 C4 D4 C4 B3 C4 D4 C4 B3 C4")),
  B(f"C5+E5+G5/4 r/4 {TR('G5','F#5','G5')}", R("C3 C4 B3 C4 D4 C4 B3 C4 C#3 C#4 B3 C#4")),
  B(f"F#5/4 r/4 {TR('F5','E5','F5')}", R("D3 D4 C#4 D4 E4 D4 C#4 D4 B2 B3 A3 B3")),
  B(f"E5/4 r/4 {TR('C5','B4','C5')}", R("C3 C4 B3 C4 D4 C4 B3 C4 A2 A3 G#3 A3")),
  B("D5/4 F5/4 D4+F4+B4/4", R("F2 F3 E3 F3 G3 F3 E3 F3 G2 G3 F#3 G3")),
  B("E4+G4+C5/4 r/4 r/4", R("C3 D3 E3 F3 G3 A3 B3 C4") + " C3/4", 'e1', 're'),
  B(f"E4+G4+C5/4 r/4 {TR('G5','F#5','G5')}", R("E2 E3 D3 E3 F3 E3 D3 E3 Eb2 Eb3 D3 Eb3"), 'e2'),
  B(f"F#5/4 r/4 {TR('F5','E5','F5')}", R("D2 D3 C#3 D3 E3 D3 C#3 D3 B1 B2 A2 B2")),
  B(f"E5/4 r/4 {TR('C5','B4','C5')}", R("C2 C3 B2 C3 D3 C3 B2 C3 A1 A2 G#2 A2")),
  B("D5/4 r/4 D4+F4+B4/4", R("F1 F2 E2 F2 G2 F2 E2 F2 G1 G2 F#2 G2")),
  B(R("C5 G4 A4 B4 C5 D5 E5 F5 G5 A5 B5 C6"), "C2+E2+G2+C3/4 r/4 r/4"),
  B(R("G5 A5 F5 G5 E5 F5 D5 E5 C5 D5 B4 D5"), "E4/8 D4/8 C4/8 F4/8 E4/8 D4/8 | G3/2."),
  B(R("C5 G4 A4 B4 C5 D5 E5 F5 G5 A5 B5 C6"), "C4+E4/4 r/4 r/4"),
  B(R("G5 A5 F5 G5 E5 F5 D5 E5 C5 D5 B4 D5"), "E4/8 D4/8 C4/8 F4/8 E4/8 D4/8 | G3/2."),
  B("C5/4 r/16 C4/16 B3/16 C4/16 r/16 E4/16 D#4/16 E4/16", "C4+E4/4 C2+C3/4 E2+E3/4"),
  B("r/16 G4/16 F#4/16 G4/16 r/16 E4/16 D#4/16 E4/16 r/16 G4/16 F#4/16 G4/16", "G2+G3/4 E2+E3/4 G2+G3/4"),
  B("r/16 C5/16 B4/16 C5/16 r/16 E5/16 D#5/16 E5/16 r/16 G5/16 F#5/16 G5/16", "C2+C3/4 E2+E3/4 G2+G3/4"),
  B("C5+E5+G5+C6/4 r/4 r/4", "C3+E3+G3+C4/4 r/4 r/4", 'final'),
 ])


PIECES = {'thema': THEMA, **{f'var{i}': globals()[f'VAR{i}'] for i in range(1, 13)}}
