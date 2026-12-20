"""Re-renders an existing performance (a saved MIDI) with a different reverb into a NEW version.
    python3 rerender.py Midi/v6/k265_thema.mid --out Music/v7/k265_thema.mp3 --hall concert
Presets are in humanize.HALLS ('hall' = the original sound, 'concert', 'concert_big' = the default since v8). Writes the MP3, a copy of the
MIDI (Midi/v7/) and the settings (Midi/v7/settings/<name>.json: the source's settings plus "reverb" and the source
MIDI); `play.py --settings` replays them. Nothing is overwritten."""
import os, sys, json, argparse, datetime
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import humanize

ap = argparse.ArgumentParser(); ap.add_argument('midi'); ap.add_argument('--out', required=True)
ap.add_argument('--hall', default=humanize.DEFAULT_HALL, choices=sorted(humanize.HALLS))
a = ap.parse_args()
ab = lambda p: p if os.path.isabs(p) else os.path.join(humanize._ROOT, p)
src, out = ab(a.midi), ab(a.out)
sp = humanize.settings_path(out)
humanize.check_new(out)
if os.path.exists(sp): sys.exit(f'{sp} exists; choose a new folder (nothing is overwritten)')
old = os.path.join(os.path.dirname(src), 'settings', os.path.splitext(os.path.basename(src))[0] + '.json')
rec = json.load(open(old)) if os.path.exists(old) else {}
midi = humanize.render_version(src, out, hall=a.hall)
rec.update(mp3=os.path.basename(out), midi=os.path.relpath(midi, humanize._ROOT), made=str(datetime.date.today()),
           reverb=a.hall, reverb_params={k: v for k, v in humanize.HALLS[a.hall].items()},
           source_midi=os.path.relpath(src, humanize._ROOT))
os.makedirs(os.path.dirname(sp), exist_ok=True)
with open(sp, 'x') as f: json.dump(rec, f, indent=1)
print(f'written {out}\n  midi {midi}\n  settings {sp}')
