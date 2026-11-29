package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type pkgCache struct {
	CheckedAt time.Time `json:"checked_at"`
	Missing   []string  `json:"missing"`
}

func cachePkgs(missing []string) {
	b, _ := json.MarshalIndent(pkgCache{time.Now(), missing}, "", "  ")
	os.WriteFile(filepath.Join(dataDir("pkgs"), "installed.json"), b, 0644)
}

var spinnerFrames = []string{"◐", "◓", "◑", "◒"}

func (a *app) renderLoading(msg string, frame int) string {
	var b strings.Builder
	b.WriteString(clr + home + cb(colBg))
	for y := 0; y < a.h; y++ {
		b.WriteString(at(0, y) + strings.Repeat(" ", a.w))
	}
	topY := a.h/2 - 5
	for i, l := range mascot {
		b.WriteString(at(centerX(l, a.w), topY+i) + cf(colAccent) + l + reset + cb(colBg))
	}
	sp := spinnerFrames[frame%len(spinnerFrames)]
	line := sp + "  " + msg
	b.WriteString(at(centerX(line, a.w), topY+len(mascot)+2) + cf(colText) + line + reset + cb(colBg))
	return b.String()
}

// runs before the splash screen: starts the voice/deps sidecar, checks for
// missing tooling, tries a silent (passwordless) install, and otherwise
// leaves a note for the status bar telling the person what to run by hand.
func (a *app) runDepCheck() {
	a.voice = startVoice()
	if !a.voice.ok {
		a.deps = depStatus{checked: true, note: "python3 not found — voice/deps sidecar disabled"}
		return
	}
	a.voice.checkDeps()
	frame := 0
	deadline := time.After(6 * time.Second)
	var missing, pkgs []string
wait1:
	for {
		select {
		case line := <-a.voice.out:
			if strings.HasPrefix(line, "CHECK_RESULT ") {
				body := strings.TrimPrefix(line, "CHECK_RESULT ")
				parts := strings.SplitN(body, " | ", 2)
				if parts[0] != "none" {
					missing = strings.Split(parts[0], ",")
				}
				if len(parts) > 1 && parts[1] != "" {
					pkgs = strings.Split(parts[1], ",")
				}
				break wait1
			}
		case <-deadline:
			break wait1
		case <-time.After(80 * time.Millisecond):
			a.t.flush(a.renderLoading("checking environment...", frame))
			frame++
		}
	}

	if len(missing) == 0 {
		a.deps = depStatus{checked: true}
		cachePkgs(nil)
		return
	}

	a.voice.install(pkgs)
	installDeadline := time.After(45 * time.Second)
wait2:
	for {
		select {
		case line := <-a.voice.out:
			if strings.HasPrefix(line, "INSTALL_DONE ") {
				ok := strings.TrimPrefix(line, "INSTALL_DONE ") == "ok"
				if ok {
					a.deps = depStatus{checked: true}
					cachePkgs(nil)
				} else {
					a.deps = depStatus{checked: true, missing: missing,
						note: "missing: " + strings.Join(missing, ", ") + " — run: sudo pacman -S --needed " + strings.Join(pkgs, " ")}
					cachePkgs(missing)
				}
				break wait2
			}
		case <-installDeadline:
			a.deps = depStatus{checked: true, missing: missing,
				note: "missing: " + strings.Join(missing, ", ") + " — run: sudo pacman -S --needed " + strings.Join(pkgs, " ")}
			cachePkgs(missing)
			break wait2
		case <-time.After(80 * time.Millisecond):
			a.t.flush(a.renderLoading("preparing environment ("+strings.Join(pkgs, " ")+")...", frame))
			frame++
		}
	}
}
