package main

import "strings"

type modelEntry struct {
	name string
	tag  string
}

// Friendly picker labels map directly to installed Ollama model IDs.
var modelList = []modelEntry{
	{"Opus 4.6", "llama3.2:3b"},
	{"Opus 5", "qwen3:4b-q8_0"},
	{"Sonnet 5.5", "qwen3:8b"},
}

func modelTagForName(name string) string {
	for _, m := range modelList {
		if m.name == name { return m.tag }
	}
	return defaultAgentModel
}

var effortList = []string{"Low", "Medium", "High", "Extra", "Max"}

func (a *app) openModel() {
	a.modelOpen = true
	a.modelSel = 0
	if a.model == "" {
		a.model = "Opus 4.6"
	}
	if a.effort == "" {
		a.effort = "Medium"
	}
}

func (a *app) modelMove(d int) {
	a.modelSel += d
	if a.modelSel < 0 {
		a.modelSel = 0
	}
	if a.modelSel > 1 { a.modelSel = 1 }
}

func (a *app) modelEnter() {
	if a.modelSel == 0 {
		a.effortOpen = true
		efSel := 0
		for i, e := range effortList {
			if e == a.effort { efSel = i }
		}
		a.effortSel = efSel
		return
	}
	a.listSel = 0
	a.modelListOpen = true
}

func (a *app) listMove(d int) {
	a.listSel += d
	if a.listSel < 0 {
		a.listSel = 0
	}
	if a.listSel >= len(modelList) {
		a.listSel = len(modelList) - 1
	}
}

func (a *app) listEnter() {
	if len(modelList) == 0 {
		return
	}
	m := modelList[a.listSel]
	a.model = m.name
	a.modelListOpen = false
	a.modelOpen = false
	a.status = "model set to " + m.name
}

func (a *app) effortMove(d int) {
	a.effortSel += d
	if a.effortSel < 0 {
		a.effortSel = 0
	}
	if a.effortSel >= len(effortList) {
		a.effortSel = len(effortList) - 1
	}
}

func (a *app) effortEnter() {
	a.effort = effortList[a.effortSel]
	a.effortOpen = false
	a.modelOpen = false
	a.status = "effort set to " + a.effort
}

func modelSupportsThinking(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	// Qwen3 Instruct-2507 is explicitly non-thinking and does not emit think tokens.
	if strings.Contains(m, "qwen3-4b-instruct-2507") || strings.Contains(m, "qwen3-4b-instruct") {
		return false
	}
	for _, marker := range []string{"qwen3", "deepseek-r1", "qwq", "gpt-oss", "reasoner", "thinking"} {
		if strings.Contains(m, marker) { return true }
	}
	return false
}
