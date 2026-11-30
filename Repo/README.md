# FreeCode Go

A terminal coding-assistant UI written in Go. The TUI uses the Go standard
library and can be built offline.

## Agent backend

Chat is connected to an Ollama-compatible API. By default FreeCode sends requests to the configured remote server below, using `llama3.2:3b`. The model picker includes:

| FreeCode label | Ollama model ID |
| --- | --- |
| Opus 4.6 | `llama3.2:3b` |
| Opus 5 | `qwen3:4b-q8_0` |
| Sonnet 5.5 | `qwen3:8b` |

The header and model picker show only the friendly model labels. FreeCode asks
for concise user-facing approach summaries on complex tasks rather than exposing
private step-by-step reasoning.

The default endpoint is the supplied Cloudflare Quick Tunnel:
`https://tigers-neon-spouse-sunrise.trycloudflare.com`

Override it and the model if needed:

```sh
export FREECODE_OLLAMA_URL="https://tigers-neon-spouse-sunrise.trycloudflare.com"
export FREECODE_OLLAMA_MODEL="llama3.2:3b"
```

Quick Tunnel URLs are temporary, and this endpoint may be publicly accessible without authentication. Do not send sensitive data; verify endpoint ownership and stop the tunnel when unused. For local Ollama, set `FREECODE_OLLAMA_URL=http://127.0.0.1:11434`.

## What's real vs. stubbed

The TUI features are implemented: sessions, projects, permissions, model and
effort picker, the plus menu, microphone recording, and text-to-speech.

The conversational agent is connected to Ollama-compatible chat. It sends recent
chat history and prompt documents in `agent/prompts/`, then displays the model's response.

**Tool execution status:** tool schemas are currently reference/experimental and may not be available in the current build. Verify functionality before relying on tools to modify files or run commands.

## Local Ollama mode

Run FreeCode against a model installed on the local Ollama server:

```bash
ollama serve
ollama pull llama3.2:3b
freecode -l llama3.2:3b
```

`freecode -l <model>` requires Ollama CLI and a running local server at `127.0.0.1:11434`. It verifies the model is installed and forces the local endpoint.

## Updating FreeCode

```bash
freecode pull
freecode upgrade
freecode upgrade --confirm
```

The CLI upgrade commands refresh source and rebuild the installed executable; they update only the local installation.

## Build and run

```sh
go build -o freecode .
./freecode
```

No third-party Go modules are required.

## Remote Ollama

```sh
export FREECODE_OLLAMA_URL="https://tigers-neon-spouse-sunrise.trycloudflare.com"
```

The endpoint accepts a tunnel base URL (without `/api`). `FREECODE_REMOTE_URL` remains a fallback. Quick Tunnel links are temporary and can expose the API to anyone with the link.

## Windows installation

Run `install.cmd` (or `install.ps1`) from this directory, or use the root README's bootstrap. The installer downloads source and the official Go compiler, verifies the Go archive SHA-256, installs Git for Windows/Git Bash if needed, builds `freecode.exe`, and adds the install directory to the user's PATH. It does not use winget or require WSL.

## Android

See [Android companion](Android/README.md). This is a native touch-first starter source, not a published APK yet.
