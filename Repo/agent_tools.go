package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

type toolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

var loadedTools []toolSpec
var loadedPrompts = map[string]string{}

// loads the tool JSON specs and XML prompts that ship alongside the binary
// under agent/tools and agent/prompts. nothing here is reachable by the
// person -- it's scaffolding for whatever real agent backend gets wired into
// agent.go later. the person can only view the loaded list (read-only),
// never invoke a tool directly.
func loadAgentScaffold() {
	toolsDir := sidecarPath(filepath.Join("agent", "tools"))
	if ents, err := os.ReadDir(toolsDir); err == nil {
		for _, e := range ents {
			if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
				continue
			}
			b, err := os.ReadFile(filepath.Join(toolsDir, e.Name()))
			if err != nil {
				continue
			}
			var ts toolSpec
			if json.Unmarshal(b, &ts) == nil && ts.Name != "" {
				loadedTools = append(loadedTools, ts)
			}
		}
	}

	promptsDir := sidecarPath(filepath.Join("agent", "prompts"))
	if ents, err := os.ReadDir(promptsDir); err == nil {
		for _, e := range ents {
			if e.IsDir() || filepath.Ext(e.Name()) != ".xml" {
				continue
			}
			b, err := os.ReadFile(filepath.Join(promptsDir, e.Name()))
			if err == nil {
				loadedPrompts[e.Name()] = string(b)
			}
		}
	}
	logTool("scaffold.load", "", "tools="+strconv.Itoa(len(loadedTools))+" prompts="+strconv.Itoa(len(loadedPrompts)))
}

func (a *app) openTools() {
	a.toolsOpen = true
	a.toolSel = 0
}

func (a *app) toolsMove(d int) {
	a.toolSel += d
	if a.toolSel < 0 {
		a.toolSel = 0
	}
	if a.toolSel >= len(loadedTools) {
		a.toolSel = len(loadedTools) - 1
	}
}
