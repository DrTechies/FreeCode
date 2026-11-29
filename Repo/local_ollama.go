package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// runLocalMode handles the explicit -l <model> startup mode. It returns
// handled=false for ordinary launches so the normal TUI can start.
func runLocalMode(args []string) (handled bool, exitCode int) {
	if len(args) == 0 || args[0] != "-l" {
		return false, 0
	}
	if len(args) != 2 || strings.TrimSpace(args[1]) == "" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(os.Stderr, "usage: freecode -l <ollama-model>")
		return true, 2
	}
	model := strings.TrimSpace(args[1])
	ollama, err := exec.LookPath("ollama")
	if err != nil {
		fmt.Fprintln(os.Stderr, "[freecode] local mode:", "Ollama is not installed or is not on PATH")
		return true, 1
	}

	// Force both the Ollama CLI and FreeCode to use the local daemon.
	if err := os.Setenv("OLLAMA_HOST", "http://127.0.0.1:11434"); err != nil {
		fmt.Fprintln(os.Stderr, "[freecode] local mode:", err)
		return true, 1
	}
	cmd := exec.Command(ollama, "list")
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "[freecode] local mode: cannot reach local Ollama; start it with 'ollama serve'")
		return true, 1
	}
	found := false
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == model {
			found = true
			break
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "[freecode] local mode: model %q is not installed; run 'ollama pull %s'\n", model, model)
		return true, 1
	}

	if err := os.Setenv("FREECODE_OLLAMA_URL", "http://127.0.0.1:11434"); err != nil {
		fmt.Fprintln(os.Stderr, "[freecode] local mode:", err)
		return true, 1
	}
	if err := os.Setenv("FREECODE_OLLAMA_MODEL", model); err != nil {
		fmt.Fprintln(os.Stderr, "[freecode] local mode:", err)
		return true, 1
	}
	_ = os.Unsetenv("FREECODE_REMOTE_URL")
	fmt.Printf("[freecode] local Ollama mode: %s\n", model)
	return false, 0
}
