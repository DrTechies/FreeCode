# ⚠ Warnings

- The agent backend is a **stub**: every message gets a red `404 AGENT NOT FOUND`. No real AI is wired up yet.
- Installers use `sudo` to write to `/etc/Freecode` and `/usr/local/bin`/`/usr/local/lib`. They use `sudo -n` (non-interactive) — if you have no cached credentials, they print the exact command for you to run instead of prompting mid-install.
- Voice features (mic recording, TTS) shell out to `arecord`/`parecord` and `espeak-ng`. If those aren't installed, the dependency screen will try to install them for you.
- Nothing is sent anywhere except package-manager installs and fetching this repo over HTTPS.

Full detail: [`repo/mainb/warning.md`](repo/mainb/warning.md).
