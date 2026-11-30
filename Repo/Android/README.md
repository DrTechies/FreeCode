# FreeCode Android

Native Android companion for FreeCode. The mobile interface is a terminal-shaped command surface with chat, attachments, voice input, and spoken replies.

## Connect through the same tunnel as desktop

1. On the PC that hosts the model, start Ollama and install a model (for example `ollama pull llama3.2:3b`).
2. Start the [FreeCode API service](https://github.com/DrTechies/FreeCode-api) on that PC. It listens on `127.0.0.1:8080`.
3. In another terminal, expose that local API port using Cloudflare Tunnel:

   ```bash
   cloudflared tunnel --url http://127.0.0.1:8080
   ```

4. Copy the current public HTTPS address printed by Cloudflare.
5. In FreeCode Android, open `CFG`, paste the address into `SERVER URL`, then tap `TEST` and `SAVE`.

That's it. Android sends chat requests to `/api/chat`, the API forwards them to Ollama on the PC, and no API keys, access tokens, provider credentials, or sign-in are involved. Use the same public address in desktop clients.

The address may change when the tunnel is restarted; update the SERVER URL if it changes.

## Features

- Terminal-first layout with tap-operated controls
- Server URL setting and connection test
- Android document picker for images, text, and source files
- Speech-to-text and spoken assistant replies
- Conversation history sent to the configured backend
- No credential fields or account setup

## Security

The API is unauthenticated by design. Anyone who knows the public address can submit prompts and use your PC's CPU/GPU resources. Keep the address private, stop the tunnel when it is not needed, and never expose Ollama's port `11434` directly.

## Build and install

GitHub Actions builds the Android debug APK and updates the rolling Android release:

[Open Android releases](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

A debug APK is unsigned for production distribution and may show Android sideloading warnings. Only install builds you trust.
