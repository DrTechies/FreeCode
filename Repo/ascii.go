package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func asciiPath(name string) string { return filepath.Join(dataDir("ascii"), name) }

// reads path as json into out; if it doesn't exist yet, seeds it from def
// first. either way out ends up holding the json content (which is also
// now user-editable on disk for next time).
func loadOrSeedJSON(path string, def interface{}, out interface{}) {
	b, err := os.ReadFile(path)
	if err != nil {
		db, _ := json.MarshalIndent(def, "", "  ")
		os.WriteFile(path, db, 0644)
		b = db
	}
	json.Unmarshal(b, out)
}

// moves the mascot/wordmark/spinner ascii art out of the binary and into
// ascii/*.json under dataDir, so they're editable without a rebuild.
func initAscii() {
	var m []string
	loadOrSeedJSON(asciiPath("mascot.json"), mascot, &m)
	if len(m) > 0 {
		mascot = m
	}

	defWF := map[string][]string{}
	for k, v := range wfont {
		defWF[string(k)] = v
	}
	var wf map[string][]string
	loadOrSeedJSON(asciiPath("wordmark_font.json"), defWF, &wf)
	if len(wf) > 0 {
		nf := map[rune][]string{}
		for k, v := range wf {
			if len(k) > 0 {
				nf[rune(k[0])] = v
			}
		}
		wfont = nf
		wordmark = wordmarkLines("FREECODE")
	}

	var sp []string
	loadOrSeedJSON(asciiPath("spinner.json"), spinnerFrames, &sp)
	if len(sp) > 0 {
		spinnerFrames = sp
	}
}
