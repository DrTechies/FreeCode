# FreeCode Go

FreeCode is a terminal coding assistant written in Go. Its terminal interface and core CLI build with the Go standard library.

## Connect through your ngrok tunnel

All desktop builds use the same connection setting. Start Ollama on the PC that hosts your model, then expose its local API on port 11434 with ngrok. Use host-header rewriting so Ollama receives its expected local hostname:

The built-in default is `https://stood-chug-grid.ngrok-free.dev`. To override it, set `FREECODE_OLLAMA_URL`:

Linux / macOS:
```bash
export FREECODE_OLLAMA_URL="https://YOUR-CURRENT-PUBLIC-HTTPS-ADDRESS"
freecode
```

Windows PowerShell:
```powershell
$env:FREECODE_OLLAMA_URL = "https://YOUR-CURRENT-PUBLIC-HTTPS-ADDRESS"
freecode.exe
```

The client automatically sends requests to `/api/chat`. No API key, token, sign-in, or provider credential is used. The built-in ngrok endpoint is used when no override is set. To use Ollama on the same computer instead, launch `freecode -l <installed-model>`.

The ngrok command for this configured endpoint is `ngrok http --host-header=rewrite 11434`. Keep the tunnel running while using FreeCode.

## Android

Android uses the same direct Ollama endpoint and is preconfigured with the same ngrok address. See [Android README](Android/README.md).

## Security

The API is intentionally unauthenticated. Anyone who knows the public address can submit prompts and use the host PC's CPU/GPU resources. Keep the address private and stop the tunnel when it is not needed. This setup exposes Ollama port `11434` directly through ngrok. Anyone who obtains the URL can submit model requests and consume your PC resources; keep the URL private and stop the tunnel when finished.

## What's implemented

- Terminal sessions, projects, permissions, model and effort selection
- Agent requests with bounded tool execution and permission prompts
- File read/write, search, directory listing, Git inspection, and shell tools
- Microphone recording and text-to-speech sidecar support
- Local Ollama mode and remote no-auth tunnel mode

## Updating FreeCode

```bash
freecode pull       # download the latest source only
freecode update     # build and install from the source already pulled
freecode upgrade    # alias of update
freecode check      # check the remote branch and append the result to update-check.log
freecode uupdate    # pull, build, and install immediately
freecode uupgrade   # alias of uupdate
freecode live-updates
```

`freecode live-updates` asks whether to enable automatic updates. Select with `<` or `>` and press Enter. Choosing No prints `Live Updates Cancelled`; choosing Yes checks the remote branch every 60 seconds and installs new commits automatically. Update checks are logged in `~/.local/share/freecode/update-check.log` (or the equivalent XDG data directory).

`update --confirm` is not supported. Run `freecode update` to build and install the source already pulled, or `freecode uupdate` to pull and install in one command.

## Build

```bash
go test ./...
go build -trimpath -o freecode .
```

GitHub Actions builds Linux x86-64/ARM64, macOS Intel/Apple Silicon, and Windows x64 binaries, and packages the browser extension. Android is built by its own workflow.
