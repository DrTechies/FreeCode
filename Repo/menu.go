package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
)

func sidecarPath(name string) string {
	exe, err := os.Executable()
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(exe), name)
}

func runSidecar(args ...string) []byte {
	p := sidecarPath(filepath.Join("dist", "menu.js"))
	if _, err := os.Stat(p); err != nil {
		return nil
	}
	out, err := exec.Command("node", append([]string{p}, args...)...).Output()
	if err != nil {
		return nil
	}
	return out
}

func menuDesignSystems() []dsEntry {
	out := runSidecar("design-systems")
	var r []dsEntry
	if out != nil {
		json.Unmarshal(out, &r)
	}
	if len(r) == 0 {
		r = []dsEntry{{Name: "freecode (default)", Desc: "rust-orange accent, dark plum bg", Colors: []string{"#d66c4a"}}}
	}
	return r
}

func menuPlugins() []plugEntry {
	out := runSidecar("plugins")
	var r []plugEntry
	if out != nil {
		json.Unmarshal(out, &r)
	}
	if len(r) == 0 {
		r = []plugEntry{{Name: "(node not found)", Desc: "install node to load real plugin list", Enabled: false}}
	}
	return r
}
