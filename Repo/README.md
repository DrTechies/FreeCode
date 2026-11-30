# FreeCode Go

A terminal coding-assistant UI written in Go. The TUI uses the Go standard
library and can be built offline.

## Agent backend

Chat is connected to an Ollama-compatible API. By default FreeCode sends
requests to `http://127.0.0.1:11434/api/chat` using the Ollama model `llama3.2:3b` by default. The model picker includes:

| FreeCode label | Ollama model ID |
| --- | --- |
| Opus 4.6 | `llama3.2:3b` |
| Opus 5 | `qwen3:4b-q8_0` |
| Sonnet 5.5 | `qwen3:8b` |

The header and model picker show the actual Ollama ID alongside the friendly
label. FreeCode asks for concise user-facing approach summaries on complex
tasks rather than exposing private step-by-step reasoning.

Configure a different Ollama-compatible endpoint or model with:

```sh
export FREECODE_OLLAMA_URL="http://127.0.0.1:11434"
export FREECODE_OLLAMA_MODEL="llama3.2:3b"
```

For the currently running Cloudflare Quick Tunnel, configure the endpoint
with:

```sh
export FREECODE_OLLAMA_URL="https://offices-say-celebs-vampire.trycloudflare.com"
```

This is a temporary URL and will change when the Quick Tunnel restarts. A
public Quick Tunnel exposes the Ollama API to anyone who has the URL; only use
it on a trusted network/session and stop the tunnel when finished.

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

## Local Ollama mode

Run FreeCode against a model installed on the local Ollama server:

```bash
ollama serve
ollama pull llama3.2:3b
freecode -l llama3.2:3b
```

`freecode -l <model>` requires the Ollama CLI and a running local Ollama server at `127.0.0.1:11434`. It verifies that the requested model is already installed, forces FreeCode to use the local endpoint and selected model, and then opens the normal FreeCode TUI. If the model is missing, pull it with `ollama pull <model>`. This mode does not use a configured remote FreeCode/Ollama endpoint.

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
The startup manifest notice can stage an update from the configured archive. The CLI upgrade commands above provide a source-build workflow for replacing the local executable.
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
