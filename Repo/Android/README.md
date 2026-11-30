# FreeCode Android

Native Android companion for FreeCode, built with Kotlin and Jetpack Compose.

The phone interface follows the desktop terminal app rather than a generic chat template:
- Dark plum terminal surfaces, rust-orange accent, and subtle borders from the desktop palette
- Compact `freecode` header with project path, model, and effort
- Terminal-style `you` / `freecode` conversation labels
- Command composer with prompt marker and compact attach / mic / call controls
- Model and effort picker, session panel, and endpoint settings

## Build

The GitHub Actions workflow builds a debug APK whenever files under `Repo/Android/` change. It uploads a workflow artifact and updates the prerelease asset:

[Download the latest Android APK](https://github.com/DrTechies/FreeCode/releases/download/android-latest/app-debug.apk)

If the direct asset link returns a temporary gateway error, open the [Android release page](https://github.com/DrTechies/FreeCode/releases/tag/android-latest) and download `app-debug.apk` from Assets.

## Notes

- This is a debug APK, not a Play Store release.
- Android may ask you to approve installation from your browser or file manager.
- Set the compatible Ollama endpoint in Settings. The default Cloudflare Quick Tunnel is temporary and can stop working; do not send sensitive information to an untrusted endpoint.
- Remote shell/tool execution is intentionally disabled in the Android client.
- Attach, microphone, and call controls are visual placeholders and are not wired to real Android features yet.
