# ⚠ before you run this installer

`install.sh` (Linux) / `installm.sh` (macOS) / `installw.bat` (Windows) will:

- ask for `sudo` (non-interactively, via `sudo -n`) to:
  - create `/etc/Freecode/{cache,logs,ascii,pkgs,perm}` for app data
  - install missing system deps (Go, a C compiler, git, python3, NetworkManager, etc.) with your package manager
  - copy the built binary to `/usr/local/lib/freecode/` and symlink it to `/usr/local/bin/freecode`
- if it has no cached `sudo` credentials, it will **not** prompt you for a password mid-install — it prints the exact command to run yourself and stops there
- if `/etc` isn't writable at all, it falls back to `~/.local/share/freecode` and tells you

Nothing is sent over the network except package-manager installs and fetching this repo. The agent backend is a stub (`404 AGENT NOT FOUND`) — no API keys, no remote calls, no data leaves your machine.

Uninstall: delete `/usr/local/bin/freecode`, `/usr/local/lib/freecode`, and `/etc/Freecode` (or `~/.local/share/freecode`).
