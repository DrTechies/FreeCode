Agent: ChatGPT
N: 000002
Note: Updated release build and tool permission behavior.
Project: 6 18 5 5 3 15 4 5

# FreeCode Android

Native Android companion for FreeCode. Install the APK and open it: the server address is already built in. No account, API key, token, environment variable, or server URL setup is required.

The app connects directly to Ollama on the host PC through the configured ngrok endpoint. The default URL is `https://stood-chug-grid.ngrok-free.dev`; no separate FreeCode bridge service is needed.

## Important

The bundled address is the configured ngrok domain. Start the tunnel on the Ollama host with `ngrok http --host-header=rewrite 11434`. Keep that tunnel running while the Android app is in use.

The API is unauthenticated. Anyone who knows the public address can submit prompts and use the host PC's CPU/GPU resources. Keep the URL private and stop the tunnel when it is not needed. This tunnel forwards directly to Ollama, so anyone with the URL can submit model requests and use the host PC resources.

## Features

- Terminal-first chat interface
- Preconfigured direct Ollama endpoint
- Android document picker for images, text, and source files
- Speech-to-text and conversational voice mode (listen, answer aloud, then listen again)
- No credential fields or account setup\n- Markdown rendering for headings, lists, inline formatting, fenced code, links, quotes, tables, and task-list syntax\n- Multilingual responses (Arabic and other languages)\n- Permission prompts for AI-requested workspace file tools\n- Workspace file tools: read, write, delete single files, list, and search; all scoped to FreeCode's private workspace; no shell/PowerShell access

## Build and install

GitHub Actions builds the installable `app-release.apk` and updates the rolling Android release:

[Open Android releases](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

CI builds app-release.apk, not app-debug.apk. Local make build and make install also use the release variant; when no release key is configured locally, it is signed with the debug key so it can be installed. CI uses the configured release key when available or a temporary CI key otherwise. APKs signed with different keys cannot update each other; uninstall the previous copy if Android reports a signature conflict. Only install builds you trust.
