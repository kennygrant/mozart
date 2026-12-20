#!/bin/sh
# Fetch the piano used for all the audio: GeneralUser GS by S. Christian Collins
# (https://www.schristiancollins.com/generaluser), from the author's GitHub repository.
# It is 32 MB, so it is not kept in this repository. Run from anywhere:
#     sh scripts/get_soundfont.sh
set -e
cd "$(dirname "$0")/.."
mkdir -p soundfonts
FILE=soundfonts/GeneralUser-GS.sf2
WANT=9575028c7a1f589f5770fccc8cff2734566af40cd26ed836944e9a5152688cfe   # SHA-256 of version 2.0.3

sum() { if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi; }

if [ -f "$FILE" ] && [ "$(sum "$FILE")" = "$WANT" ]; then
  echo "$FILE is already here and correct."; exit 0
fi
curl -L --fail -o "$FILE" https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/main/GeneralUser-GS.sf2
if [ "$(sum "$FILE")" != "$WANT" ]; then
  echo "The downloaded file is not version 2.0.3 (its checksum differs). The author may have published a newer one;"
  echo "it will probably still work, but the audio will not match the published files exactly."; exit 1
fi
echo "Saved $FILE"
