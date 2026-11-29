package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const defaultSourceURL = "https://github.com/DrTechies/FreeCode.git"

func runCLI(args []string) (bool, int) {
	if len(args) == 0 {
		return false, 0
	}

	switch args[0] {
	case "-l":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" || strings.HasPrefix(args[1], "-") {
			fmt.Fprintln(os.Stderr, "usage: freecode -l <ollama-model>")
			return true, 2
		}
		if err := configureLocalOllama(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, "[freecode] local mode:", err)
			return true, 1
		}
		// Continue into the normal FreeCode TUI with the selected local model.
		return false, 0

	case "pull":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "usage: freecode pull")
			return true, 2
		}
		if err := pullSource(); err != nil {
			fmt.Fprintln(os.Stderr, "[freecode] pull failed:", err)
			return true, 1
		}
		return true, 0

	case "upgrade":
		if len(args) == 2 && args[1] == "--automatic" {
			fmt.Println("[freecode] step 1/3: pulling latest source")
			if err := pullSource(); err != nil {
				fmt.Fprintln(os.Stderr, "[freecode] automatic upgrade stopped:", err)
				return true, 1
			}
			fmt.Println("[freecode] step 2/3: building upgrade candidate")
			if err := buildUpgrade(); err != nil {
				fmt.Fprintln(os.Stderr, "[freecode] automatic upgrade stopped:", err)
				return true, 1
			}
			fmt.Println("[freecode] step 3/3: confirming and installing upgrade")
			if err := confirmUpgrade(); err != nil {
				fmt.Fprintln(os.Stderr, "[freecode] automatic upgrade stopped:", err)
				return true, 1
			}
			fmt.Println("[freecode] automatic upgrade complete.")
			return true, 0
		}

		if len(args) == 2 && args[1] == "--confirm" {
			if err := confirmUpgrade(); err != nil {
				fmt.Fprintln(os.Stderr, "[freecode] confirmation failed:", err)
				return true, 1
			}
			return true, 0
		}

		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "usage: freecode upgrade [--confirm|--automatic]")
			return true, 2
		}
		if err := buildUpgrade(); err != nil {
			fmt.Fprintln(os.Stderr, "[freecode] upgrade failed:", err)
			return true, 1
		}
		return true, 0
	default:
		return false, 0
	}
}

func sourceRef() string {
	ref := strings.TrimSpace(os.Getenv("FREECODE_SOURCE_REF"))
	if ref == "" {
		return "main"
	}
	return ref
}

func sourceURL() string {
	url := strings.TrimSpace(os.Getenv("FREECODE_SOURCE_URL"))
	if url == "" {
		return defaultSourceURL
	}
	return url
}

func freecodeDataDir() (string, error) {
	base := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "freecode"), nil
}

func sourceCheckout() (string, error) {
	dir, err := freecodeDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "source"), nil
}

func runCommand(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func pullSource() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is required; install Git and retry")
	}
	checkout, err := sourceCheckout()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(checkout), 0755); err != nil {
		return err
	}

	if _, err := os.Stat(filepath.Join(checkout, ".git")); errors.Is(err, os.ErrNotExist) {
		if _, statErr := os.Stat(checkout); statErr == nil {
			return fmt.Errorf("%s exists but is not a Git checkout; move it aside and retry", checkout)
		}
		fmt.Printf("[freecode] cloning %s (%s)\n", sourceURL(), sourceRef())
		return runCommand("", "git", "clone", "--branch", sourceRef(), "--single-branch", sourceURL(), checkout)
	} else if err != nil {
		return err
	}

	status := exec.Command("git", "-C", checkout, "status", "--porcelain")
	out, err := status.Output()
	if err != nil {
		return fmt.Errorf("checking source checkout: %w", err)
	}
	if strings.TrimSpace(string(out)) != "" {
		return fmt.Errorf("source checkout has local changes; commit or stash them before pulling (%s)", checkout)
	}

	fmt.Printf("[freecode] fetching %s\n", sourceRef())
	if err := runCommand("", "git", "-C", checkout, "fetch", "--prune", "origin", sourceRef()); err != nil {
		return err
	}
	return runCommand("", "git", "-C", checkout, "reset", "--hard", "FETCH_HEAD")
}

func upgradeStagePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".freecode-update", "new"), nil
}

func buildUpgrade() error {
	checkout, err := sourceCheckout()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(checkout, ".git")); err != nil {
		return fmt.Errorf("source checkout not found; run 'freecode pull' first")
	}
	buildDir := filepath.Join(checkout, "Repo")
	if _, err := os.Stat(filepath.Join(buildDir, "go.mod")); err != nil {
		return fmt.Errorf("source checkout is missing Repo/go.mod")
	}
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("Go is required to build upgrades; install Go and retry")
	}

	stage, err := upgradeStagePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(stage), 0700); err != nil {
		return err
	}
	_ = os.Remove(stage)
	fmt.Printf("[freecode] building from %s\n", buildDir)
	if err := runCommand(buildDir, "go", "build", "-o", stage, "."); err != nil {
		_ = os.Remove(stage)
		return err
	}
	if err := os.Chmod(stage, 0755); err != nil {
		return err
	}
	fmt.Println("[freecode] upgrade candidate built. Run 'freecode upgrade --confirm' to install it.")
	return nil
}

func confirmUpgrade() error {
	stage, err := upgradeStagePath()
	if err != nil {
		return err
	}
	info, err := os.Stat(stage)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no upgrade candidate found; run 'freecode upgrade' first")
		}
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("upgrade candidate is invalid")
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
		exe = resolved
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return err
	}

	if runtime.GOOS == "windows" {
		return scheduleWindowsInstall(stage, exe)
	}

	if err := os.Rename(stage, exe); err == nil {
		fmt.Println("[freecode] installed. The next launch will use the updated version.")
		return nil
	}

	// System-wide installs commonly live under /usr/local and require elevation.
	if _, err := exec.LookPath("sudo"); err == nil {
		cmd := exec.Command("sudo", "install", "-m", "0755", stage, exe)
		cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
		if runErr := cmd.Run(); runErr == nil {
			_ = os.Remove(stage)
			fmt.Println("[freecode] installed. The next launch will use the updated version.")
			return nil
		} else {
			return fmt.Errorf("could not replace %s: %w", exe, runErr)
		}
	}
	return fmt.Errorf("cannot replace %s: permission denied (run with sufficient permissions)", exe)
}

func scheduleWindowsInstall(stage, exe string) error {
	script := filepath.Join(filepath.Dir(stage), "apply-update.cmd")
	quote := func(s string) string { return strings.ReplaceAll(s, "%", "%%") }
	body := "@echo off\r\nping 127.0.0.1 -n 3 >nul\r\nmove /Y \"" + quote(stage) + "\" \"" + quote(exe) + "\" >nul\r\n"
	if err := os.WriteFile(script, []byte(body), 0600); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/c", "start", "", script)
	if err := cmd.Start(); err != nil {
		return err
	}
	fmt.Println("[freecode] installer scheduled. Close FreeCode; the update will replace the executable.")
	return nil
}


// configureLocalOllama verifies that Ollama is installed, running, and has
// the requested model before forcing this FreeCode process to use localhost.
func configureLocalOllama(model string) error {
	ollama, err := exec.LookPath("ollama")
	if err != nil {
		return fmt.Errorf("Ollama is not installed or is not on PATH; install Ollama first (https://ollama.com/download)")
	}
	// Force the Ollama CLI check to use the local daemon even if the user's
	// shell normally points OLLAMA_HOST at a remote server.
	if err := os.Setenv("OLLAMA_HOST", "http://127.0.0.1:11434"); err != nil {
		return err
	}
	cmd := exec.Command(ollama, "list")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("could not contact the local Ollama server; start it with 'ollama serve' and retry")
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
		return fmt.Errorf("model %q is not installed locally; run 'ollama pull %s' and retry", model, model)
	}
	if err := os.Setenv("FREECODE_OLLAMA_URL", "http://127.0.0.1:11434"); err != nil {
		return err
	}
	if err := os.Setenv("FREECODE_OLLAMA_MODEL", model); err != nil {
		return err
	}
	// Ignore any configured remote endpoint in local mode.
	_ = os.Unsetenv("FREECODE_REMOTE_URL")
	fmt.Printf("[freecode] local mode enabled — Ollama model: %s\n", model)
	return nil
}
