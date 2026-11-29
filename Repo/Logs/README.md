# Logs/

No logs ship in the repo — this folder is a placeholder documenting where they live at runtime.

Freecode writes a JSON-lines audit log of every tool-handling event (agent contact, mic start/stop, voice calls, permission decisions) to:

```
/etc/Freecode/logs/tools.log
```

or `~/.local/share/freecode/logs/tools.log` if `/etc` wasn't writable at install time. Each line is one JSON object: `{"time", "tool", "detail", "result"}`.
