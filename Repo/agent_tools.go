package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// Keep the agent functional when the binary is installed without its source
// sidecar directory. Local sidecar files may override these defaults.
//go:embed agent/tools/*.json agent/prompts/*.xml
var embeddedAgentFiles embed.FS

type toolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

var loadedTools []toolSpec
var loadedPrompts = map[string]string{}

func loadAgentScaffold() {
	loadedTools = nil
	loadedPrompts = map[string]string{}

	toolFiles, _ := fs.Glob(embeddedAgentFiles, "agent/tools/*.json")
	for _, embeddedPath := range toolFiles {
		name := filepath.Base(embeddedPath)
		b, err := embeddedAgentFiles.ReadFile(embeddedPath)
		if err != nil { continue }
		// A deliberately installed sidecar can override the embedded schema.
		if external, err := os.ReadFile(sidecarPath(filepath.Join("agent", "tools", name))); err == nil {
			var override toolSpec
			if json.Unmarshal(external, &override) == nil && override.Name != "" { b = external }
		}
		var spec toolSpec
		if json.Unmarshal(b, &spec) == nil && spec.Name != "" { loadedTools = append(loadedTools, spec) }
	}

	promptFiles, _ := fs.Glob(embeddedAgentFiles, "agent/prompts/*.xml")
	for _, embeddedPath := range promptFiles {
		name := filepath.Base(embeddedPath)
		b, err := embeddedAgentFiles.ReadFile(embeddedPath)
		if err != nil { continue }
		if external, err := os.ReadFile(sidecarPath(filepath.Join("agent", "prompts", name))); err == nil { b = external }
		loadedPrompts[name] = string(b)
	}
	logTool("scaffold.load", "", "tools="+strconv.Itoa(len(loadedTools))+" prompts="+strconv.Itoa(len(loadedPrompts)))
}

func (a *app) openTools() {
	a.toolsOpen = true
	a.toolSel = 0
}

func (a *app) toolsMove(d int) {
	a.toolSel += d
	if a.toolSel < 0 { a.toolSel = 0 }
	if a.toolSel >= len(loadedTools) { a.toolSel = len(loadedTools)-1 }
}
