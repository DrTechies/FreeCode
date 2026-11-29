# FAQ

**Does the agent actually do anything?**
No — not yet. Every message gets a red `404 AGENT NOT FOUND`. The full tool-spec/prompt scaffold (`agent/tools/*.json`, `agent/prompts/*.xml`) is wired up and loaded at startup, waiting for a real backend to be plugged into `runAgent()` in `agent.go`.

**Why does it need sudo?**
To write `/etc/Freecode/{cache,logs,ascii,pkgs,perm}` and to install missing system packages (Go, a C compiler, git, python3, NetworkManager, espeak-ng...) and symlink the binary into `/usr/local/bin`. It only ever uses `sudo -n` (non-interactive) — if there's no cached sudo session, it prints the exact command for you to run yourself rather than prompting from inside the raw-mode terminal.

**No root / can't write `/etc`?**
Falls back to `~/.local/share/freecode` automatically, and tells you the one-time fix command if you want the system-wide path instead.

**Does this work on Windows?**
Only inside Git Bash, MSYS2, or WSL — freecode puts the terminal in raw mode via `stty`, which native `cmd.exe`/PowerShell can't do. `mainb/installw.bat` builds and installs the binary either way, but running it needs one of those POSIX-like shells.

**Mic / voice call do nothing?**
They need the Python voice sidecar (`Scripts/voice.py`) running with `espeak-ng` and `arecord`/`parecord` installed. The dependency screen on first launch tries to install what's missing.

**Where's the design-system / plugin data come from?**
`Scripts/ts/menu.ts`, precompiled to `Scripts/dist/menu.js` so end users only need a bare `node`, not a TypeScript toolchain.
