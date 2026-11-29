# Changelog

## v1.0.0
- Initial public build: full TUI (sessions, projects, permissions, model/effort picker, `+` menu, mic + TTS voice), Go + Python + TypeScript, agent backend stubbed (`404 AGENT NOT FOUND`).
- `/etc/Freecode` data directory (`cache/`, `logs/`, `ascii/`, `pkgs/`, `perm/`) with graceful fallback to `~/.local/share/freecode`.
- Agent tool/prompt scaffold (`agent/tools/*.json`, `agent/prompts/*.xml`) loaded at startup, not yet wired to a real backend.
- Installers for Linux, macOS, and Windows (Git Bash/WSL/MSYS2), plus a Chrome companion extension.
