package main

import (
	"encoding/json"
	"bufio"
	"fmt"
	"strings"
	"time"
	"os"
	"path/filepath"
)

type terminalEntry struct {
	Time     time.Time
	Tool     string
	Command  string
	Output   string
	ExitCode int
	Duration time.Duration
}

func (a *app) addTerminalEntry(tool, command, output string, exitCode int, elapsed time.Duration) {
	entry := terminalEntry{
		Time: time.Now(), Tool: tool, Command: command,
		Output: strings.TrimSpace(output), ExitCode: exitCode, Duration: elapsed,
	}
	if len(entry.Output) > 128*1024 { entry.Output = entry.Output[:128*1024] + "\n... output truncated in terminal history" }
	a.terminalLog = append(a.terminalLog, entry)
	if dataDir("logs") != "" {
		if b, err := json.Marshal(entry); err == nil {
			path := filepath.Join(dataDir("logs"), "terminal.jsonl")
			if file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
				_, _ = file.Write(append(b, '\n'))
				_ = file.Close()
			}
		}
	}
	if len(a.terminalLog) > 200 {
		a.terminalLog = append([]terminalEntry(nil), a.terminalLog[len(a.terminalLog)-200:]...)
	}
	a.terminalSel = len(a.terminalLog)-1
}

func (a *app) terminalMove(delta int) {
	a.terminalSel += delta
	if a.terminalSel < 0 { a.terminalSel = 0 }
	if a.terminalSel >= len(a.terminalLog) { a.terminalSel = len(a.terminalLog)-1 }
}

func (a *app) renderTerminal() string {
	w, h := a.w-8, a.h-4
	if w > 110 { w = 110 }
	if w < 30 { w = a.w-2 }
	if h < 8 { h = 8 }
	x, y := (a.w-w)/2, (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "terminal output · ctrl+t / esc to close"))
	if len(a.terminalLog) == 0 {
		b.WriteString(rowPlain(x+2, y+2, w-4, "No AI commands or tools have run in this session yet.", colDim, colCard))
		b.WriteString(rowPlain(x+2, y+h-1, w-4, "Commands and their real output will appear here.", colDim, colCard))
		return b.String()
	}
	idx := a.terminalSel
	if idx < 0 { idx = 0 }
	if idx >= len(a.terminalLog) { idx = len(a.terminalLog)-1 }
	e := a.terminalLog[idx]
	header := fmt.Sprintf("[%d/%d] %s  %s  exit %d  %s", idx+1, len(a.terminalLog), e.Time.Format("15:04:05"), e.Tool, e.ExitCode, e.Duration.Round(time.Millisecond))
	b.WriteString(rowPlain(x+2, y+1, w-4, header, colAccent2, colCard))
	cmd := e.Command
	if cmd == "" { cmd = "(no shell command; tool: "+e.Tool+")" }
	b.WriteString(rowPlain(x+2, y+2, w-4, "$ "+cmd, colText, colCard))
	b.WriteString(rowPlain(x+2, y+3, w-4, "OUTPUT", colAccent, colCard))
	lines := strings.Split(e.Output, "\n")
	visible := h-6
	if visible < 1 { visible = 1 }
	start := 0
	if len(lines) > visible { start = len(lines)-visible }
	for i, line := range lines[start:] {
		if i >= visible { break }
		if visLen(line) > w-4 { line = string([]rune(line)[:w-4]) }
		b.WriteString(rowPlain(x+2, y+4+i, w-4, line, colText, colCard))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "↑/↓: previous/next execution · newest entries at bottom", colDim, colCard))
	return b.String()
}

func toolCommand(name string, args map[string]any) string {
	if name == "bash" {
		if command, ok := args["command"].(string); ok { return command }
	}
	b, err := json.Marshal(args)
	if err != nil { return fmt.Sprint(args) }
	return string(b)
}


// parseTextToolCall handles models that emit a complete tool envelope as
// ordinary assistant text instead of Ollama's structured tool_calls field.
// Only a whole JSON object (optionally inside one JSON code fence) is accepted.
func parseTextToolCall(content string) (string, map[string]any, bool) {
	raw := strings.TrimSpace(content)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) < 3 || !strings.HasPrefix(strings.TrimSpace(lines[0]), "```") || strings.TrimSpace(lines[len(lines)-1]) != "```" {
			return "", nil, false
		}
		raw = strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	}
	if !strings.HasPrefix(raw, "{") || !strings.HasSuffix(raw, "}") { return "", nil, false }
	var envelope struct {
		Name string `json:"name"`
		Parameters map[string]any `json:"parameters"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil { return "", nil, false }
	name := strings.TrimSpace(envelope.Name)
	if name == "" { return "", nil, false }
	args := envelope.Parameters
	if args == nil { args = envelope.Arguments }
	if args == nil { args = map[string]any{} }
	for _, spec := range loadedTools {
		if spec.Name == name { return name, args, true }
	}
	return "", nil, false
}

func loadTerminalHistory() []terminalEntry {
	path := filepath.Join(dataDir("logs"), "terminal.jsonl")
	file, err := os.Open(path)
	if err != nil { return nil }
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 256*1024)
	var entries []terminalEntry
	for scanner.Scan() {
		var entry terminalEntry
		if json.Unmarshal(scanner.Bytes(), &entry) == nil { entries = append(entries, entry) }
	}
	if len(entries) > 200 { entries = entries[len(entries)-200:] }
	return entries
}
