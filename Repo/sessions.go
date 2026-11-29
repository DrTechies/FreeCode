package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

func cfgDir() string {
	h, _ := os.UserHomeDir()
	d := filepath.Join(h, ".config", "freecode")
	os.MkdirAll(d, 0755)
	return d
}

func sessFile() string { return filepath.Join(cfgDir(), "sessions.json") }

func loadSessions() []session {
	b, err := os.ReadFile(sessFile())
	if err != nil {
		return []session{}
	}
	var s []session
	json.Unmarshal(b, &s)
	return s
}

func saveSessions(s []session) {
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(sessFile(), b, 0644)
}

func newSession(project string) session {
	id := fmt.Sprintf("%x", rand.Int63())
	now := time.Now()
	return session{ID: id, Title: "New session", Project: project, Created: now, Updated: now}
}

func (a *app) touchSession() {
	if a.curSess < 0 || a.curSess >= len(a.sessions) {
		return
	}
	a.sessions[a.curSess].Updated = time.Now()
	saveSessions(a.sessions)
}

func agoStr(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}
