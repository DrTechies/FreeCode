#!/usr/bin/env bash
# freecode installer — macOS (homebrew)
set -e

REPO="https://github.com/DrTechies/FreeCode"
RAW="https://raw.githubusercontent.com/DrTechies/FreeCode/main"
LIBDIR="/usr/local/lib/freecode"
BINLINK="/usr/local/bin/freecode"

say() { printf '\033[38;2;224;122;85m[freecode]\033[0m %s\n' "$1"; }
warn() { printf '\033[38;2;240;95;95m[freecode]\033[0m %s\n' "$1"; }

say "before you run this: ${RAW}/Repo/mainb/warning.md"
echo

if ! command -v brew >/dev/null 2>&1; then
    warn "homebrew not found. install it first: https://brew.sh"
    exit 1
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
cd "$WORK"

say "fetching freecode..."
git clone --depth 1 "$REPO" src >/dev/null 2>&1
cd src/Repo

have() { command -v "$1" >/dev/null 2>&1; }

say "checking dependencies..."
MISSING=()
have go || MISSING+=(go)
have cc || have clang || MISSING+=(gcc)
have git || MISSING+=(git)
have python3 || MISSING+=(python3)
have espeak-ng || MISSING+=(espeak-ng)

if [ ${#MISSING[@]} -gt 0 ]; then
    say "missing: ${MISSING[*]}, installing via brew..."
    brew install "${MISSING[@]}" || {
        warn "brew install failed. run this yourself, then re-run this installer:"
        echo "    brew install ${MISSING[*]}"
        exit 1
    }
fi

say "building..."
go build -o freecode .

say "installing to ${LIBDIR} (needs sudo)..."
if sudo -n mkdir -p "$LIBDIR" 2>/dev/null; then
    sudo -n cp -a freecode agent "$LIBDIR"/
    sudo -n mkdir -p "$LIBDIR/dist"
    sudo -n cp -a Scripts/voice.py "$LIBDIR/voice.py"
    sudo -n cp -a Scripts/dist/menu.js "$LIBDIR/dist/menu.js"
    sudo -n ln -sf "${LIBDIR}/freecode" "$BINLINK"
    say "installed. type 'freecode' in any terminal."
else
    warn "no cached sudo — run these yourself:"
    echo "    sudo mkdir -p $LIBDIR $LIBDIR/dist"
    echo "    sudo cp -a $(pwd)/freecode $(pwd)/agent $LIBDIR/"
    echo "    sudo cp -a $(pwd)/Scripts/voice.py $LIBDIR/voice.py"
    echo "    sudo cp -a $(pwd)/Scripts/dist/menu.js $LIBDIR/dist/menu.js"
    echo "    sudo ln -sf $LIBDIR/freecode $BINLINK"
    exit 1
fi

say "/etc/Freecode will be created on first run (falls back to ~/.local/share/freecode if /etc isn't writable)."
