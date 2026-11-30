# FreeCode Go

FreeCode is a terminal coding assistant written in Go. Its terminal interface and core CLI build with the Go standard library.

## Model connection

FreeCode uses local Ollama by default. Start Ollama, install a model, then launch FreeCode:

```bash
ollama serve
ollama pull llama3.2:3b
freecode
```

The default endpoint is `http://127.0.0.1:11434/api/chat`. FreeCode does not start a web server on port 8080, and it does not depend on a Cloudflare tunnel for local use.

To use the separate FreeCode API service instead, configure its HTTPS tunnel URL and a FreeCode API key:

```bash
export FREECODE_OLLAMA_URL="https://spoke-quarterly-random-cet.trycloudflare.com"
export FREECODE_API_TOKEN="fc_your_generated_key"
freecode
```

PowerShell:

```powershell
$env:FREECODE_OLLAMA_URL = "https://spoke-quarterly-random-cet.trycloudflare.com"
$env:FREECODE_API_TOKEN = "fc_your_generated_key"
freecode
```

The Go client sends the token as an Authorization bearer header. The provider credential stays on the API server and must never be copied into a client or committed to Git.

See [FreeCode API](https://github.com/DrTechies/FreeCode-api) for API server setup and the second tunnel (port 8080).

## Local PC bridge for Android

If you want Android to use your computer's local Ollama model instead of the FreeCode API provider, start the authenticated bridge:

```bash
python3 Repo/Android/server/freecode_bridge.py
```

Then, in another terminal:

```bash
cloudflared tunnel --url http://127.0.0.1:8765
```

This local bridge is separate from the FreeCode API service on port 8080. The bridge prints its own access token.

## What's implemented

- Terminal sessions, projects, permissions, model and effort selection
- Agent requests with bounded tool execution and permission prompts
- File read/write, search, directory listing, Git inspection, and shell tools
- Microphone recording and text-to-speech sidecar support
- Local Ollama mode and authenticated remote API mode

## Build

```bash
go test ./...
go build -trimpath -o freecode .
```

The desktop workflow publishes Windows, Linux, and macOS builds, including supported ARM64 variants. The Android companion is built by its own workflow; see [Android README](Android/README.md).
