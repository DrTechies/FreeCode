# FreeCode Android

Native Android companion for FreeCode. Install the APK and open it: the server address is already built in. No account, API key, token, environment variable, or server URL setup is required.

The app connects to the shared FreeCode API endpoint embedded in the release. The API forwards requests to the Ollama model running on the host PC.

## Important

The bundled address is a Cloudflare Quick Tunnel URL and can change when the host restarts its tunnel. If it changes, a new client build with the updated address must be published; users should not need to enter it manually.

The API is unauthenticated. Anyone who knows the public address can submit prompts and use the host PC's CPU/GPU resources. Keep it private, stop the tunnel when not needed, and never expose Ollama port 11434 directly.

## Features

- Terminal-first chat interface
- Preconfigured shared server endpoint
- Android document picker for images, text, and source files
- Speech-to-text and spoken assistant replies
- No credential fields or account setup

## Build and install

GitHub Actions builds the Android debug APK and updates the rolling Android release:

[Open Android releases](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

A debug APK is unsigned for production distribution and may show Android sideloading warnings. Only install builds you trust.
