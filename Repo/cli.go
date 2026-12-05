package main

import (
	"errors"
	"bufio"
	"time"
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
	case "pull":
		if len(args) != 1 { fmt.Fprintln(os.Stderr, "usage: freecode pull"); return true, 2 }
		if err := pullSource(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] pull failed:", err); return true, 1 }
		return true, 0
	case "update", "upgrade":
		if len(args) != 1 { fmt.Fprintln(os.Stderr, "usage: freecode update|upgrade"); return true, 2 }
		if err := buildUpgrade(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] update failed:", err); return true, 1 }
		if err := confirmUpgrade(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] install failed:", err); return true, 1 }
		return true, 0
	case "uupdate", "uupgrade":
		if len(args) != 1 { fmt.Fprintln(os.Stderr, "usage: freecode uupdate|uupgrade"); return true, 2 }
		if err := pullSource(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] pull failed:", err); return true, 1 }
		if err := buildUpgrade(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] build failed:", err); return true, 1 }
		if err := confirmUpgrade(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] install failed:", err); return true, 1 }
		return true, 0
	case "check":
		if len(args) != 1 { fmt.Fprintln(os.Stderr, "usage: freecode check"); return true, 2 }
		if err := checkSourceUpdate(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] check failed:", err); return true, 1 }
		return true, 0
	case "live-updates":
		if len(args) != 1 { fmt.Fprintln(os.Stderr, "usage: freecode live-updates"); return true, 2 }
		return true, runLiveUpdates()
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


func updateLogPath() (string, error) {
 dir, err := freecodeDataDir()
 if err != nil { return "", err }
 if err := os.MkdirAll(dir, 0700); err != nil { return "", err }
 return filepath.Join(dir, "update-check.log"), nil
}

func logUpdateCheck(message string) error {
 path, err := updateLogPath(); if err != nil { return err }
 f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); if err != nil { return err }
 defer f.Close()
 _, err = fmt.Fprintf(f, "%s %s\\n", time.Now().Format(time.RFC3339), message)
 return err
}

func checkSourceUpdate() error {
 checkout, err := sourceCheckout(); if err != nil { return err }
 if _, err := os.Stat(filepath.Join(checkout, ".git")); err != nil { return fmt.Errorf("source checkout not found; run 'freecode pull' first") }
 cmd := exec.Command("git", "ls-remote", sourceURL(), "refs/heads/"+sourceRef())
 out, err := cmd.Output(); if err != nil { return err }
 remote := strings.Fields(string(out)); if len(remote) == 0 { return fmt.Errorf("could not find remote branch %s", sourceRef()) }
 headCmd := exec.Command("git", "-C", checkout, "rev-parse", "HEAD")
 headOut, err := headCmd.Output(); if err != nil { return err }
 local := strings.TrimSpace(string(headOut))
 message := "up to date ("+local[:minInt(len(local), 12)]+")"
 if remote[0] != local { message = "update available: "+remote[0][:minInt(len(remote[0]), 12)] }
 if err := logUpdateCheck(message); err != nil { return err }
 fmt.Println("[freecode] "+message)
 return nil
}

func minInt(a,b int) int { if a < b { return a }; return b }

func runLiveUpdates() int {
 fmt.Println("Would you like to auto-update everytime a new release drops? This may cause session data loss sometimes.")
 fmt.Println()
 fmt.Println("[  Yes  ]  |  [  No  ]")
 fmt.Println("Use < and > to select, then press Enter.")
 selected := 0
 reader := bufio.NewReader(os.Stdin)
 for {
  fmt.Printf("\\r[ %s ]  |  [ %s ]", map[bool]string{true:"Yes",false:"  Yes  "}[selected==0], map[bool]string{true:"No",false:"  No  "}[selected==1])
  b, err := reader.ReadByte(); if err != nil { fmt.Println(); fmt.Fprintln(os.Stderr, "[freecode] input failed:", err); return 1 }
  if b == '<' { selected = 0 } else if b == '>' { selected = 1 } else if b == '\\n' || b == '\\r' { break }
 }
 fmt.Println()
 if selected == 1 { fmt.Println("Live Updates Cancelled"); return 0 }
 fmt.Println("[freecode] Live Updates enabled. Checking every 60 seconds. Press Ctrl+C to stop.")
 ticker := time.NewTicker(60*time.Second); defer ticker.Stop()
 for {
  if err := checkAndInstallLiveUpdate(); err != nil { fmt.Fprintln(os.Stderr, "[freecode] live update check:", err) }
  <-ticker.C
 }
}

func checkAndInstallLiveUpdate() error {
 checkout, err := sourceCheckout(); if err != nil { return err }
 if _, err := os.Stat(filepath.Join(checkout, ".git")); err != nil { return fmt.Errorf("source checkout not found; run 'freecode pull' first") }
 cmd := exec.Command("git", "ls-remote", sourceURL(), "refs/heads/"+sourceRef())
 out, err := cmd.Output(); if err != nil { return err }
 fields := strings.Fields(string(out)); if len(fields)==0 { return fmt.Errorf("remote branch not found") }
 head, err := exec.Command("git","-C",checkout,"rev-parse","HEAD").Output(); if err != nil { return err }
 if fields[0] == strings.TrimSpace(string(head)) { return logUpdateCheck("live update: no changes") }
 fmt.Println("[freecode] new update found; pulling and installing")
 if err := pullSource(); err != nil { return err }
 if err := buildUpgrade(); err != nil { return err }
 if err := confirmUpgrade(); err != nil { return err }
 return logUpdateCheck("live update installed: "+fields[0])
}
