# freecode

A Claude-Code-themed, opencode-style terminal agent shell. The TUI itself is
pure Go stdlib (zero deps, builds offline), with two small sidecars:

- `Scripts/voice.py` (Python, stdlib only) — dependency checking/install,
  mic recording, and text-to-speech.
- `Scripts/ts/menu.ts`, precompiled to `Scripts/dist/menu.js` — the "+"
  menu's Design System and Plugins lists. You only need `node` at runtime,
  not a TypeScript toolchain (the committed `dist/menu.js` is already built).

See [`Help/FAQ.md`](Help/FAQ.md) and [`Help/Keybindings.md`](Help/Keybindings.md)
for more, [`Versions/CHANGELOG.md`](Versions/CHANGELOG.md) for release notes,
and [`mainb/`](mainb) for the installers.

## What's real vs stubbed

Working: splash, sessions (persisted to
`~/.config/freecode/sessions.json`), project/file browser, command
palette, model + effort picker, the "+" attach menu (file browser, design
system list that actually re-themes the accent color, plugin toggle list),
permission prompts before any agent contact, mic recording via
`arecord`/`parecord`, text-to-speech via `espeak-ng`, and a startup check
that looks for `gcc`, `go`, `git`, `bash`, `python3`, `pip3`, `node`, `npm`,
`nmcli` (NetworkManager) and `espeak-ng`, trying a silent
`sudo -n pacman -S` if anything's missing and otherwise telling you the
exact command to run.

Stubbed on purpose: there is no agent backend wired in. Sending a message
or placing a voice call walks through the real permission flow and then
always answers with a red `404 AGENT NOT FOUND` (spoken aloud on a voice
call) — see `agent.go`, the one place meant to be replaced with a real
call (Claude API, a local model, whatever you want).

## Build & run

```sh
go build -o freecode .
./freecode
```

No `go.sum`, no network access needed to build the Go binary. The Python
and Node sidecars are optional — freecode runs without them, just with
voice/design-system/plugin features degraded or disabled.

## Keys

See [`Help/Keybindings.md`](Help/Keybindings.md) for the full table.

## Wiring up a real agent

`agent.go`'s `runAgent()` is the only function that needs to change. Replace
its body with a real call out and push the response into `a.msgs` the same
way the stub does (and through `a.voice.say(...)` if you want it spoken on
a call too).

## Rebuilding the TypeScript sidecar

Only needed if you edit `Scripts/ts/menu.ts`:

```sh
npx --yes --package=typescript@5 -- tsc Scripts/ts/menu.ts --target es2019 \
  --module commonjs --outDir Scripts/dist --lib es2019 --strict
```
