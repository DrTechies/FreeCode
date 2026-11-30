# FreeCode Android

Native Android client for FreeCode. The mobile interface is a terminal-shaped command surface, not a conventional chat layout.

## Features

- Terminal-first layout using `>`, `|`, `/`, brackets and compact text controls
- Tap-operated settings, quick commands, send, attach, microphone and voice controls
- Android document picker; image attachments are sent as image data and common text/code files are sent as text
- Speech-to-text using Android's speech recognition activity
- Voice mode with spoken assistant replies (push-to-talk speech recognition plus spoken replies; not a telephone call)
- Short interface sound cues
- Conversation history sent to the configured backend
- Secure local storage for the server URL and access token
- Supports either the FreeCode API service or the local Ollama bridge

## Option A — FreeCode API (second tunnel, port 8080)

Use this when you want FreeCode to call your configured API provider rather than Ollama running on your PC.

1. Set up the [FreeCode API repository](https://github.com/DrTechies/FreeCode-api) and provide the private provider credential as `ALL_TOKEN` in the API server process environment. Do not put the provider credential in `.env`, Android, browser code, client tokens, or Git.
2. Start the API service from that repository:

   ```bash
   python3 server.py
   ```

3. In another terminal, start the second tunnel:

   ```bash
   cloudflared tunnel --url http://127.0.0.1:8080
   ```

4. Open the local API landing page at `http://127.0.0.1:8080` and generate a FreeCode API key.
5. In Android, open `CFG`, set `SERVER URL` to `https://spoke-quarterly-random-cet.trycloudflare.com`, set `ACCESS TOKEN` to the generated `fc_...` key, tap `TEST`, then `SAVE`.

The API server stores only a hash of each FreeCode key. The private provider credential is read from `ALL_TOKEN` by the server process. A GitHub Actions secret is not automatically available to a server running on your PC; set the same environment variable in that local server process without committing it.

## Option B — local Ollama bridge (port 8765)

Use this when you want your PC's local Ollama installation to handle inference.

### Requirements

- Ollama installed and running
- At least one model installed in Ollama
- Python 3.9+
- `cloudflared` installed

Check Ollama:

```bash
ollama list
```

If Ollama is not running as a background service:

```bash
ollama serve
```

### Terminal 1 — start the bridge

From the FreeCode repository root:

```bash
python3 Repo/Android/server/freecode_bridge.py
```

The bridge selects an installed Ollama model and prints a random access token. Keep this terminal open.

### Terminal 2 — start the local bridge tunnel

```bash
cloudflared tunnel --url http://127.0.0.1:8765
```

In Android `CFG`, enter the tunnel URL and the bridge token, then tap `TEST` and `SAVE`.

## Understanding the ports

| Service | Local port | Tunnel target |
| --- | ---: | --- |
| FreeCode API service | 8080 | `http://127.0.0.1:8080` |
| Local Ollama bridge | 8765 | `http://127.0.0.1:8765` |
| Ollama itself | 11434 | Keep local; do not expose it directly |

A tunnel only forwards traffic to a running local service. If you start the tunnel before the server, Cloudflare reports `connection refused`. FreeCode's Go terminal app itself does not listen on port 8080.

Quick Tunnels are temporary and their URLs change when restarted. Keep the matching server and tunnel running. Do not share access tokens or API keys.

## Build and install

The GitHub Actions workflow builds the Android APK and updates the latest Android release:

[Open the Android release page](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

The workflow publishes a signed release APK when all four Android signing secrets are configured; otherwise it publishes a debug APK. Android may show sideloading or Play Protect warnings for APKs installed outside Google Play. Do not ignore a warning you do not understand.

## Stable signing setup

The repository owner must create a signing keystore locally and add these GitHub Actions secrets:

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`
- `ANDROID_STORE_PASSWORD`

Never commit the keystore or passwords. Keep a secure backup; losing the keystore prevents compatible updates to existing signed installations.

## Limitations

- Voice chat is push-to-talk speech recognition plus spoken replies; it is not a continuous background microphone or a cellular/VoIP call.
- Text, common source files and images are supported as attachments. Other binary formats are identified but not parsed.
- The local bridge is intended for development on a trusted machine. For a permanent public service, use managed hosting, access controls and usage limits.
