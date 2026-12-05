package main

import (
	"fmt"
	"strings"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if handled, code := runCLI(os.Args[1:]); handled {
		os.Exit(code)
	}
	if handled, code := runLocalMode(os.Args[1:]); handled {
		os.Exit(code)
	}
	applyStagedUpdate()
	fsNote := ensureDataDirs()
	initAscii()
	loadAgentScaffold()

	t := newTerm()
	w, h := t.size()
	a := &app{t: t, w: w, h: h, scr: scrSplash, sessions: loadSessions(), curSess: 0}
	a.terminalLog = loadTerminalHistory()
	a.permAlwaysYes = loadPermAlways()
	cwd, _ := os.Getwd()
	a.cwd = cwd
	a.projRoot = cwd
	a.checkRemoteRelease()

	fmt.Print(altOn + hideCur)
	t.raw()
	defer func() {
		t.restore()
		fmt.Print(showCur + altOff)
	}()

	a.runDepCheck()
	if a.status == "" {
		if a.deps.note != "" {
			a.status = a.deps.note
		} else if fsNote != "" {
			a.status = fsNote
		}
	}

	draw(a)
	for !a.quit {
		k := t.readKey()

		// Terminal emulators can change the current pane size when another
		// terminal/tab/split is opened or closed. Poll even while no key is
		// pressed so the TUI both shrinks and restores immediately.
		resized := syncTerminalSize(a)
		if k == "" {
			if resized || a.scr == scrSplash {
				if a.scr == scrSplash { a.frame++ }
				draw(a)
			}
			continue
		}

		handleKey(a, k)
		if a.quit { break }
		syncTerminalSize(a)
		draw(a)
	}
	if a.voice != nil && a.voice.ok {
		a.voice.quit()
	}
}

func draw(a *app) {
	if a.scr == scrSplash {
		a.t.flush(a.renderSplash())
	} else {
		a.t.flush(a.renderMain())
	}
}

func handleKey(a *app, k string) {
	if k == "ctrl+c" {
		a.quit = true
		return
	}
	if a.scr == scrSplash {
		if k == "enter" || k == " " {
			a.scr = scrMain
			if len(a.sessions) == 0 {
				s := newSession(a.cwd)
				a.sessions = append(a.sessions, s)
				saveSessions(a.sessions)
				a.curSess = 0
			}
		}
		return
	}

	// overlays, innermost first
	if a.terminalOpen {
		switch k {
		case "up": a.terminalMove(-1)
		case "down": a.terminalMove(1)
		case "esc", "ctrl+t": a.terminalOpen = false
		case "home": a.terminalSel = 0
		case "end": a.terminalSel = len(a.terminalLog)-1
		}
		return
	}
	if a.toolsOpen {
		switch k {
		case "up":
			a.toolsMove(-1)
		case "down":
			a.toolsMove(1)
		case "esc":
			a.toolsOpen = false
		}
		return
	}
	if a.dsOpen {
		switch k {
		case "up":
			a.dsMove(-1)
		case "down":
			a.dsMove(1)
		case "enter":
			a.dsEnter()
		case "esc":
			a.dsOpen = false
		}
		return
	}
	if a.plugOpen {
		switch k {
		case "up":
			a.plugMove(-1)
		case "down":
			a.plugMove(1)
		case "enter":
			a.plugToggle()
		case "esc":
			a.plugOpen = false
		}
		return
	}
	if a.attachOpen {
		switch k {
		case "up":
			a.attachMove(-1)
		case "down":
			a.attachMove(1)
		case "enter":
			a.attachEnter()
		case "esc":
			a.attachOpen = false
		}
		return
	}
	if a.modelListOpen {
		switch k {
		case "up":
			a.listMove(-1)
		case "down":
			a.listMove(1)
		case "enter":
			a.listEnter()
		case "esc":
			a.modelListOpen = false
		}
		return
	}
	if a.effortOpen {
		switch k {
		case "up":
			a.effortMove(-1)
		case "down":
			a.effortMove(1)
		case "enter":
			a.effortEnter()
		case "esc":
			a.effortOpen = false
		}
		return
	}
	if a.modelOpen {
		switch k {
		case "up":
			a.modelMove(-1)
		case "down":
			a.modelMove(1)
		case "enter":
			a.modelEnter()
		case "esc":
			a.modelOpen = false
		}
		return
	}
	if a.perm == permAsking {
		switch k {
		case "1":
			a.permChoose(1)
		case "2":
			a.permChoose(2)
		case "3":
			a.permChoose(3)
		}
		return
	}
	if a.paletteOpen {
		switch k {
		case "up":
			a.paletteMove(-1)
		case "down":
			a.paletteMove(1)
		case "enter":
			a.paletteRun()
		case "esc":
			a.paletteOpen = false
		}
		return
	}
	if a.projOpen {
		switch k {
		case "up":
			a.projMove(-1)
		case "down":
			a.projMove(1)
		case "enter":
			a.projEnter()
		case "s":
			a.projSelect()
		case "esc":
			a.projOpen = false
		}
		return
	}

	switch k {
	case "y":
		if strings.HasPrefix(a.status, "update available:") { a.stageRemoteUpdate() }
	case "ctrl+p":
		a.paletteOpen = true
		a.paletteSel = 0
	case "ctrl+o":
		a.openModel()
	case "ctrl+a":
		a.openAttach()
	case "ctrl+u":
		a.openAttachBrowser()
	case "ctrl+r":
		a.toggleMic()
	case "ctrl+t":
		a.terminalOpen = true
		if len(a.terminalLog) > 0 { a.terminalSel = len(a.terminalLog)-1 }
	case "ctrl+v":
		a.voiceCall()
	case "tab":
		a.openProjects()
	case "ctrl+q":
		a.quit = true
	case "enter":
		if a.input != "" {
			prompt := a.input
			a.input = ""
			a.msgs = append(a.msgs, chatMsg{kind: mkUser, text: prompt, ts: time.Now()})
			a.animateUserPrompt(prompt)
			a.requestPermission()
		}
	case "backspace":
		if len(a.input) > 0 {
			a.input = a.input[:len(a.input)-1]
		}
	default:
		if len(k) == 1 {
			a.input += k
		}
	}
}

func (a *app) toggleMic() {
	if a.voice == nil || !a.voice.ok {
		a.status = "mic unavailable: voice sidecar not running"
		return
	}
	if a.mic {
		a.voice.recStop()
		a.mic = false
		a.status = "recording saved: " + a.recPath
		logTool("voice.mic", a.recPath, "stopped")
		return
	}
	a.recPath = filepath.Join(os.TempDir(), fmt.Sprintf("freecode-%d.wav", time.Now().Unix()))
	a.voice.recStart(a.recPath)
	a.mic = true
	a.status = "recording... ctrl+r to stop"
	logTool("voice.mic", a.recPath, "started")
}

func (a *app) voiceCall() {
	if a.voice == nil || !a.voice.ok {
		a.status = "voice call unavailable: voice sidecar not running"
		return
	}
	a.status = "calling..."
	logTool("voice.call", "speaking agent response", "started")
	a.voice.say("Hey, it's freecode. Let's see what the agent says.")
	a.msgs = append(a.msgs, chatMsg{kind: mkSys, text: "voice call started"})
	a.runAgent()
	if len(a.msgs) > 0 {
		last := a.msgs[len(a.msgs)-1]
		if last.kind == mkAI || last.kind == mkErr {
			a.voice.say(last.text)
		}
	}
	logTool("voice.call", "speaking agent response", "done")
}

 
// syncTerminalSize returns true only when the active terminal dimensions
// changed. It is intentionally polled during idle input waits as well.
func syncTerminalSize(a *app) bool {
	w, h := a.t.size()
	if w == a.w && h == a.h { return false }
	a.w, a.h = w, h
	return true
}
