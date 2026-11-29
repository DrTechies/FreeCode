package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type permFile struct {
	AgentAlwaysAllow bool `json:"agent_always_allow"`
}

func permFilePath() string { return filepath.Join(dataDir("perm"), "permissions.json") }

func loadPermAlways() bool {
	b, err := os.ReadFile(permFilePath())
	if err != nil {
		return false
	}
	var p permFile
	json.Unmarshal(b, &p)
	return p.AgentAlwaysAllow
}

func savePermAlways(v bool) {
	b, _ := json.MarshalIndent(permFile{v}, "", "  ")
	os.WriteFile(permFilePath(), b, 0644)
}
