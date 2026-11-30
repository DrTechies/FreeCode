# FreeCode Android

Native Android companion for FreeCode. The mobile interface is a terminal-shaped command surface with chat, attachments, voice input, and spoken replies.

## Features

- Terminal-first layout with tap-operated controls
- Server URL setting with connection test
- Android document picker for images, text, and source files
- Speech-to-text and spoken assistant replies
- Conversation history sent to the configured backend
- No API keys, access tokens, or account setup

## Connect to your PC

1. Install and start Ollama on your PC.
2. Install a model, for example:

   ```bash
   ollama pull llama3.2:3b
   ```

3. Start the FreeCode API service from the [FreeCode API repository](https://github.com/DrTechies/FreeCode-api):

   ```bash
   cp .env.example .env
   python3 server.py
   ```

4. In another terminal, start Cloudflare Tunnel and forward it to the API's local port:

   ```bash
   cloudflared tunnel --url http://127.0.0.1:8080
   ```

5. Copy the HTTPS address printed by cloudflared.
6. In Android, open `CFG`, paste that address into `SERVER URL`, then tap `TEST` and `SAVE`.

No API key or access token is required. The API service sends requests to Ollama on the same PC.

## Optional local bridge

If you prefer the separate Android bridge, run:

```bash
python3 Repo/Android/server/freecode_bridge.py
```

Then start a Cloudflare Tunnel forwarding to port `8765` and enter the generated HTTPS address in Android settings. The bridge also has no authentication.

## Security note

Both endpoints are unauthenticated. Anyone with the public address can send prompts and use your PC's CPU/GPU resources. Keep the address private, stop the tunnel when you are not using it, and never expose Ollama's port `11434` directly.

## Build and install

GitHub Actions builds the Android debug APK and updates the rolling Android release:

[Open Android releases](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

A debug APK is unsigned for production distribution and may show Android sideloading warnings. Only install builds you trust.
