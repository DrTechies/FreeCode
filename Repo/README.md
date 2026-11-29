# FreeCode Go

A terminal coding-assistant UI written in Go. The TUI uses the Go standard
library and can be built offline.

## Agent backend

Chat is connected to an Ollama-compatible API. By default FreeCode sends
requests to `http://127.0.0.1:11434/api/chat` using the Ollama model
`qwen2.5:0.5b`. The UI displays the requested cosmetic model label
**Sonnet 5**; it is not an Anthropic model and does not call Anthropic.

Configure a different Ollama-compatible endpoint or model with:

```sh
export FREECODE_OLLAMA_URL="http://127.0.0.1:11434"
export FREECODE_OLLAMA_MODEL="qwen2.5:0.5b"
```

For a Cloudflare tunnel, set `FREECODE_OLLAMA_URL` to the current tunnel
base URL. Keep in mind that a public quick tunnel exposes the Ollama API
while it is running.

## What's real vs. stubbed

The TUI features are implemented: sessions, projects, permissions, model and
effort picker, the `+` menu, microphone recording, and text-to-speech.

The conversational agent is connected to Ollama. It sends recent chat
history and the prompt documents in `agent/prompts/`, then displays the
model's response.

**Tool execution is not implemented yet.** The JSON files under
`agent/tools/` are schemas/reference material only. The agent cannot run
shell commands, read or write project files, or fetch URLs through those
specs. The permission prompt currently approves contacting the chat backend;
it does not authorize arbitrary command execution or file changes. Do not
treat the tool list as live functionality.

## Build and run

```sh
go build -o freecode .
./freecode
```

No third-party Go modules are required.


## Remote Ollama and update manifest

Configure a local Ollama server or a FreeAdmin Cloudflare Quick Tunnel:

```sh
export FREECODE_OLLAMA_URL="https://your-name.trycloudflare.com"
export FREECODE_UPDATE_URL="https://your-name.trycloudflare.com/updates/stable.json"
```

The endpoint accepts the tunnel base URL (no `/api` suffix). `FREECODE_REMOTE_URL`
is also accepted as a fallback. The manifest can supply the default Ollama model;
`FREECODE_OLLAMA_MODEL` overrides it. FreeCode checks the optional manifest at
startup with a short timeout and displays an update notice when a version differs.
This first integration does not download or replace the executable automatically.
A Quick Tunnel exposes Ollama and update files publicly to anyone with its URL.
Keep the URL private and stop the tunnel when it is not needed.


## Windows installation

Run `install.cmd` (or `install.ps1`) from this directory, or use the root README's
`installw.bat` download command for a one-file bootstrap. The installer downloads the
latest FreeCode source and the official Go compiler directly, verifies the Go archive
SHA-256, installs Git for Windows (including Git Bash) when Git Bash is not already present,
builds `freecode.exe`, and adds the install directory to the current user's PATH.
It does not use winget or require WSL. Existing Git Bash and Go installations are
never removed by the cleanup prompt. Newly installed dependencies can be kept,
removed together, or selected individually.

Open a new PowerShell or Command Prompt window after installation and run:

```powershell
freecode
```

The optional `FREECODE_UPDATE_URL` manifest currently provides startup update
notices and a remote default model. It does not yet silently replace a running
FreeCode executable; update binaries through the FreeAdmin release process.
