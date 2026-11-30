# FreeCode Android

Native Android client for FreeCode. The mobile interface is a terminal-shaped command surface, not a conventional chat layout.

## What is implemented

- Terminal-first layout using `>`, `|`, `/`, brackets and compact text controls
- Tap-operated settings, quick commands, send, attach, microphone and voice controls
- Android document picker; image attachments are sent as image data and common text/code files are sent as text
- Speech-to-text using Android's speech recognition activity
- Voice mode with spoken assistant replies (press MIC to speak; this is in-app voice chat, not a telephone call)
- Short interface sound cues
- Conversation history sent to the local model bridge
- Model identifier stays on the bridge; the Android UI labels the interface "Claude Code"
- Authenticated local bridge with a bearer token and health check

## Fixing HTTP 502 / connecting the phone

The Android app talks to an authenticated bridge on your computer. The bridge talks to Ollama locally. A Cloudflare Quick Tunnel exposes only the bridge port; requests still require the random bearer token printed by the bridge.

### Requirements

- Ollama installed and running on the computer
- At least one model already installed in Ollama
- Python 3.9 or newer
- `cloudflared` installed

Check Ollama first:

```bash
ollama list
```

If Ollama is not already running as a background service, start it in a terminal:

```bash
ollama serve
```

### Terminal 1 — start the FreeCode bridge

From the repository root:

```bash
python3 Repo/Android/server/freecode_bridge.py
```

The bridge automatically selects the first installed Ollama model. It prints a random access token. Keep this terminal open.

### Terminal 2 — start the secure tunnel

```bash
cloudflared tunnel --url http://127.0.0.1:8765
```

Wait for the `https://....trycloudflare.com` URL. Keep this terminal open too. Quick Tunnels are temporary and the URL changes when restarted.

### In the Android app

1. Open `CFG`.
2. Paste the Quick Tunnel HTTPS URL into `SERVER URL`.
3. Paste the exact token printed in Terminal 1 into `ACCESS TOKEN`.
4. Tap `TEST`; status should become `connected`.
5. Tap `SAVE`, then send a message.

If the health test fails, check that both terminals remain running, Ollama responds to `ollama list`, the URL has no extra path after `.trycloudflare.com`, and the token is exact. The bridge listens only on localhost and the public tunnel is protected by the bearer token. Do not publish the token or send it to anyone.

The Quick Tunnel is a development connection, not permanent hosting. To use the app while the computer is off, deploy the bridge to a trusted always-on server and configure Ollama or another compatible backend there.

## Build and install

The GitHub Actions workflow builds the APK and updates the latest release:

[Open the Android release page](https://github.com/DrTechies/FreeCode/releases/tag/android-latest)

The current workflow uses a debug APK until the repository owner configures a stable release-signing key. Android may show sideloading / Play Protect warnings for APKs installed outside Google Play. Do not ignore a warning you do not understand.

## Stable signing setup (required for seamless app updates)

A stable signing key cannot be generated or uploaded by a GitHub code commit. The repository owner must create it locally and add these four GitHub Actions repository secrets:

- `ANDROID_KEYSTORE_BASE64` — base64-encoded JKS keystore
- `ANDROID_KEY_ALIAS` — key alias
- `ANDROID_KEY_PASSWORD` — private key password
- `ANDROID_STORE_PASSWORD` — keystore password

Example Linux commands (choose and safely store your own passwords; never commit the keystore):

```bash
keytool -genkeypair -v -keystore freecode-release.jks -alias freecode -keyalg RSA -keysize 4096 -validity 10000
base64 -w 0 freecode-release.jks > freecode-release.jks.base64
```

Add the base64 file contents and the three values above under GitHub repository Settings -> Secrets and variables -> Actions. Keep a secure backup of the keystore and passwords. Losing them prevents signing future compatible updates. Once all four secrets exist, the workflow automatically publishes a signed release APK instead of the debug fallback.

## Limitations

- Voice chat is push-to-talk speech recognition plus spoken replies; it is not a continuous background microphone or a cellular/VoIP call.
- Text, common source files and images are supported as attachments. Other binary formats are identified but not parsed.
- The local bridge is for development on a trusted machine. A permanent deployment should use managed HTTPS, access controls and monitoring.
