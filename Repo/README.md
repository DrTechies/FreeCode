# FreeCode Go

FreeCode is a terminal coding assistant written in Go. Its terminal interface and core CLI build with the Go standard library.

## Install and run

Install FreeCode using the platform installer in the root README, then run:

```bash
freecode
```

The current Cloudflare endpoint is already bundled into the desktop client. No environment variable, server URL entry, API key, token, sign-in, or provider credential is required. If Ollama is running locally on the same computer, you can still override the endpoint with `FREECODE_OLLAMA_URL`.

## Android

Install the APK from the [Android release](https://github.com/DrTechies/FreeCode/releases/tag/android-latest) and open it. The same endpoint is built in; there is no CFG/server URL setup.

## Tunnel maintenance

The bundled endpoint is a Cloudflare Quick Tunnel address. Quick Tunnel addresses can change after the host restarts the tunnel. When that happens, the repository and client releases must be updated with the new address. Users do not configure it themselves.

## Security

The API is intentionally unauthenticated. Anyone who knows the public address can submit prompts and use the host PC's CPU/GPU resources. Keep the address private and stop the tunnel when it is not needed. Do not expose Ollama's port 11434 directly.

## What's implemented

- Terminal sessions, projects, permissions, model and effort selection
- Agent requests with bounded tool execution and permission prompts
- File read/write, search, directory listing, Git inspection, and shell tools
- Microphone recording and text-to-speech sidecar support
- Bundled remote endpoint with optional local Ollama override

## Build

```bash
go test ./...
go build -trimpath -o freecode .
```

GitHub Actions builds Linux x86-64/ARM64, macOS Intel/Apple Silicon, and Windows x64 binaries, and packages the browser extension. Android is built by its own workflow.
