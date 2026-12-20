"""Copy the notes from scripts/k265/k265_data.py into go/cmd/mozart/notes.json,
which is built into the mozart program. Run this after changing the notes:

    python3 go/export_notes.py        (from the top of the repository)
    cd go && go test ./... && go build -o mozart ./cmd/mozart
"""
import json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', 'scripts', 'k265'))
import k265_data as D  # noqa: E402

pieces = {}
for name, pc in D.PIECES.items():
    pieces[name] = {
        'name': pc['name'], 'title': pc['title'], 'bpm': pc['bpm'], 'time': pc.get('ts', '2/4'),
        'beats_per_bar': pc.get('beats_per_bar', 2), 'tonic': pc.get('tonic', 'C'),
        'gentle_start': pc.get('gentle_start', False),
        'bars': [{'rh': b['rh'], 'lh': b['lh'], 'flags': sorted(b.get('flags', ()))} for b in pc['bars']],
    }
out = os.path.join(HERE, 'cmd', 'mozart', 'notes.json')
with open(out, 'w') as f:
    json.dump(pieces, f, indent=1)
print('written', out)
