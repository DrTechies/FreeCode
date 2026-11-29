package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type logEntry struct {
	Time   time.Time `json:"time"`
	Tool   string    `json:"tool"`
	Detail string    `json:"detail"`
	Result string    `json:"result"`
}

// one JSON line per tool-handling event, so whatever gets wired into
// agent.go later has an audit trail for free.
func logTool(tool, detail, result string) {
	f, err := os.OpenFile(filepath.Join(dataDir("logs"), "tools.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(logEntry{time.Now(), tool, detail, result})
	f.Write(append(b, '\n'))
}
