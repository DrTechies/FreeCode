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
