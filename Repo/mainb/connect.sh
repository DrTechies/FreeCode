#!/usr/bin/env bash
# freecode connect.sh — relinks an already-installed freecode (rebuild + re-symlink),
# useful after a manual `git pull` or if the /usr/local/bin link got removed.
set -e

LIBDIR="/usr/local/lib/freecode"
BINLINK="/usr/local/bin/freecode"

say() { printf '\033[38;2;224;122;85m[freecode]\033[0m %s\n' "$1"; }
warn() { printf '\033[38;2;240;95;95m[freecode]\033[0m %s\n' "$1"; }

SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$SRC"

say "rebuilding from $SRC..."
go build -o freecode .

if sudo -n mkdir -p "$LIBDIR" 2>/dev/null; then
    sudo -n cp -a freecode agent "$LIBDIR"/
    sudo -n mkdir -p "$LIBDIR/dist"
    sudo -n cp -a Scripts/voice.py "$LIBDIR/voice.py"
    sudo -n cp -a Scripts/dist/menu.js "$LIBDIR/dist/menu.js"
    sudo -n ln -sf "${LIBDIR}/freecode" "$BINLINK"
    say "relinked. 'freecode' now points at this build."
else
    warn "no cached sudo — run these yourself:"
    echo "    sudo mkdir -p $LIBDIR $LIBDIR/dist"
    echo "    sudo cp -a $SRC/freecode $SRC/agent $LIBDIR/"
    echo "    sudo cp -a $SRC/Scripts/voice.py $LIBDIR/voice.py"
    echo "    sudo cp -a $SRC/Scripts/dist/menu.js $LIBDIR/dist/menu.js"
    echo "    sudo ln -sf $LIBDIR/freecode $BINLINK"
fi
