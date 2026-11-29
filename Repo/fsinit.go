package main

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
)

const etcBase = "/etc/Freecode"

var dataBase = etcBase

// creates /etc/Freecode/{cache,logs,ascii,pkgs,perm}. that needs root, so:
// try it directly (works if freecode is already run as root), then try a
// silent passwordless sudo, and only fall back to a user-writable dir if
// neither works -- leaving a note so the person knows what to run by hand.
func ensureDataDirs() string {
	subs := []string{"cache", "logs", "ascii", "pkgs", "perm"}
	if mkAll(etcBase, subs) == nil {
		dataBase = etcBase
		return ""
	}

	args := []string{"-n", "mkdir", "-p"}
	for _, s := range subs {
		args = append(args, filepath.Join(etcBase, s))
	}
	if exec.Command("sudo", args...).Run() == nil {
		if u, err := user.Current(); err == nil {
			exec.Command("sudo", "-n", "chown", "-R", u.Uid+":"+u.Gid, etcBase).Run()
		}
		if mkAll(etcBase, subs) == nil {
			dataBase = etcBase
			return ""
		}
	}

	h, _ := os.UserHomeDir()
	fallback := filepath.Join(h, ".local", "share", "freecode")
	mkAll(fallback, subs)
	dataBase = fallback
	return "no root for /etc/Freecode — using " + fallback + " instead. run: sudo mkdir -p " + etcBase + " && sudo chown -R $USER " + etcBase
}

func mkAll(base string, subs []string) error {
	for _, s := range subs {
		if err := os.MkdirAll(filepath.Join(base, s), 0755); err != nil {
			return err
		}
	}
	return nil
}

func dataDir(sub string) string { return filepath.Join(dataBase, sub) }
