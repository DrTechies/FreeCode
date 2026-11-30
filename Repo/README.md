# FreeCode Go

FreeCode is a terminal coding assistant written in Go. Its terminal interface and core CLI build with the Go standard library.

## Connect to your local model

The default endpoint is local Ollama:

```bash
ollama serve
ollama pull llama3.2:3b
freecode
```

To connect the desktop app to your PC's FreeCode API through Cloudflare Tunnel, set the server address when launching the app.

Linux / macOS:

```bash
export FREECODE_OLLAMA_URL="https://your-public-https-address"
freecode
```

Windows PowerShell:

```powershell
$env:FREECODE_OLLAMA_URL = "https://your-public-https-address"
freecode.exe
```

No API key, bearer token, account, or provider credential is used. The API service forwards requests to Ollama on the PC that runs the service.

## Local PC bridge for Android

The Android companion can also use the optional local Ollama bridge:

```bash
python3 Repo/Android/server/freecode_bridge.py
```

Then expose the bridge's local port through Cloudflare Tunnel and enter its generated public HTTPS address in Android settings. There is no access-token field.

**Security:** the no-auth API and bridge allow anyone with their public address to submit prompts and use your PC's compute. Keep the address private and stop the tunnel when you are finished. Do not expose Ollama's own port directly.

## What's implemented

- Terminal sessions, projects, permissions, model and effort selection
- Agent requests with bounded tool execution and permission prompts
- File read/write, search, directory listing, Git inspection, and shell tools
- Microphone recording and text-to-speech sidecar support
- Local Ollama mode and remote no-auth tunnel mode

## Build

```bash
go test ./...
go build -trimpath -o freecode .
```

GitHub Actions builds Linux, Windows, and macOS binaries, including supported ARM64 variants, and packages the browser extension. Android is built by its own workflow. See [Android README](Android/README.md).
