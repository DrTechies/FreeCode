<p align="center"><img src="Readme/Assets/installations/banner.png" alt="freecode" width="720"></p>

<p align="center">
  <a href="#install-for-linux"><img src="Readme/Assets/Buttons/btn-linux.png" width="160" alt="Install for Linux"></a>
  <a href="#install-for-macos"><img src="Readme/Assets/Buttons/btn-macos.png" width="160" alt="Install for macOS"></a>
  <a href="#install-for-windows"><img src="Readme/Assets/Buttons/btn-windows.png" width="160" alt="Install for Windows"></a>
  <a href="https://github.com/DrTechies/FreeCode/releases/download/android-latest/app-debug.apk"><img src="Readme/Assets/Buttons/btn-android.svg" width="160" alt="Download and install FreeCode for Android"></a>
  <a href="Readme/EXTENSION.md"><img src="Readme/Assets/Buttons/btn-extension.png" width="160" alt="Install as extension"></a>
</p>

A Claude Code-themed, OpenCode-styled terminal agent shell for Omarchy. Includes sessions, projects, permissions, model/effort selection, and an Ollama-compatible agent backend.

> ⚠ Read [`Readme/WARNING.md`](Readme/WARNING.md) before running an installer — it covers what `sudo` is used for.

## Install for Linux
```bash
curl -fsSL https://raw.githubusercontent.com/DrTechies/FreeCode/main/Repo/mainb/install.sh | bash
```

## Install for macOS
```bash
curl -fsSL https://raw.githubusercontent.com/DrTechies/FreeCode/main/Repo/mainb/installm.sh | bash
```

## Install for Windows
Run this from **Command Prompt** (no WSL, winget, preinstalled Git Bash, or preinstalled Go required). The installer checks for Git Bash, installs the portable Git Bash runtime if missing, downloads and verifies the official Go compiler, builds FreeCode, and adds it to your user PATH.
```bat
curl.exe -fsSL https://raw.githubusercontent.com/DrTechies/FreeCode/main/Repo/mainb/installw.bat -o installw.bat && installw.bat
```
Or, if you have downloaded the repository ZIP, open `Repo` and run `install.cmd`.
After installation, open a **new** CMD or PowerShell window and run:
```powershell
freecode
```
The installer offers to clean up only the Git Bash and Go components it installed itself.

### Prebuilt desktop downloads

The rolling [desktop release](https://github.com/DrTechies/FreeCode/releases/tag/desktop-latest) includes:
- Linux: [x86-64](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/freecode-linux-amd64) and [ARM64](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/freecode-linux-arm64)
- macOS: [Intel](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/freecode-darwin-amd64) and [Apple Silicon](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/freecode-darwin-arm64)
- Windows: [x64 executable](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/freecode-windows-amd64.exe)

Checksums are included as `SHA256SUMS`.

## Install for Android
Click the Android button above to download the newest published Android APK directly. GitHub Actions builds and publishes the Android APK automatically. The current workflow publishes a debug APK; Android may show sideloading or Play Protect warnings for externally distributed APKs. See `Repo/Android/README.md` for connection and build instructions.
- Native Jetpack Compose terminal-style client with chat, settings, attachments, speech-to-text and spoken replies.
- Connects automatically to the preconfigured FreeCode API endpoint on Android, Linux, macOS, and Windows. No URL entry, API keys, or access tokens are required.
- Does not execute shell commands on the host PC.
- Voice mode is push-to-talk plus spoken replies, not a telephone or VoIP call.
- The current endpoint is bundled into the clients. If the host's Cloudflare Quick Tunnel URL changes, the repository and client releases must be updated.

See [`Repo/Android/README.md`](Repo/Android/README.md) for build instructions and status.

## Install as extension
See [`Readme/EXTENSION.md`](Readme/EXTENSION.md) — the companion popup copies platform install commands. You can also download the packaged [Chrome / Edge extension](https://github.com/DrTechies/FreeCode/releases/download/desktop-latest/FreeCode-Chrome-Extension.zip). It does not run FreeCode itself; FreeCode is a terminal app.

---

## FreeCode API service

The separate [FreeCode API repository](https://github.com/DrTechies/FreeCode-api) contains a no-auth gateway to Ollama running on your PC. Client installers already contain the current public endpoint; users do not paste URLs or configure environment variables. Anyone with the public address can use your PC resources, so keep it private and stop the tunnel when finished. Cloudflare Quick Tunnel URLs can change after restart, which requires updating the repository and publishing new clients.

See the [FreeCode API setup](https://github.com/DrTechies/FreeCode-api#readme).

---

## Updating FreeCode

FreeCode includes CLI commands for pulling source and rebuilding the installed executable:

```bash
freecode pull
freecode upgrade
freecode upgrade --confirm
```

- `freecode pull` clones or refreshes the managed source checkout at `~/.local/share/freecode/source` (or `$XDG_DATA_HOME/freecode/source`). It refuses to overwrite a checkout with local changes.
- `freecode upgrade` builds a candidate executable from the pulled `Repo/` source and stages it at `~/.freecode-update/new`. It does not replace the installed executable yet.
- `freecode upgrade --confirm` installs the staged candidate. System-wide Linux/macOS installs may ask for sudo; Windows schedules the replacement after the current process exits.
- `freecode upgrade --automatic` runs those three steps in order and stops if any step fails.

The upgrade build requires Git and Go. These commands update only this local FreeCode installation; they do not push commits or publish a FreeAdmin release.

For a local Ollama model, install and start Ollama, pull a model, then launch FreeCode with:

```bash
ollama serve
ollama pull hf.co/unsloth/Qwen3-4B-Instruct-2507-GGUF:Q4_K_M
freecode -l hf.co/unsloth/Qwen3-4B-Instruct-2507-GGUF:Q4_K_M
```

After any install, just type:
```bash
freecode
```
in a new terminal — no `./`, no path.

## Repo layout
```
FreeCode/
├── README.md, LICENSE
├── Readme/
│   ├── WARNING.md, EXTENSION.md
│   └── Assets/
│       ├── Icons/            logo + mascot PNGs
│       ├── Buttons/          Linux, macOS, Windows, Android, extension badges
│       ├── installations/    banner + warning banner
│       └── HTML/             standalone install picker page
└── Repo/                      full source
    ├── *.go, go.mod            (the TUI itself, pure Go stdlib)
    ├── agent/                  tool specs (JSON) + prompts (XML) for the agent backend
    ├── ascii/                  shipped default ASCII art (JSON)
    ├── Assets/extension/       the Chrome companion popup
    ├── Help/                   FAQ, keybindings
    ├── Logs/                   where runtime logs live (nothing shipped)
    ├── Sounds/                 where sound assets would live (none yet — TTS is live-synthesized)
    ├── Versions/               CHANGELOG
    ├── Scripts/                voice.py sidecar + the TypeScript "+" menu source/build
    ├── Android/                touch-first Android companion source
    └── mainb/                  install.sh, installm.sh, installw.bat, connect.sh, warning.md
```

---