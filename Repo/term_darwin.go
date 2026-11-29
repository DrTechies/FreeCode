//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

func terminalRaw() { _ = exec.Command("stty", "-f", "/dev/tty", "raw", "-echo").Run() }
func terminalRestore() { _ = exec.Command("stty", "-f", "/dev/tty", "sane").Run() }
func terminalSize() (int, int) {
	out, err := exec.Command("stty", "-f", "/dev/tty", "size").Output()
	w, h := 80, 24
	if err == nil { var gw, gh int; if _, e := fmt.Sscanf(string(out), "%d %d", &gh, &gw); e == nil { if gw > 0 { w=gw }; if gh > 0 { h=gh } } }
	return w, h
}
func stdinHasMore(fd, timeoutMs int) bool {
	var r syscall.FdSet
	if fd < 0 || fd/32 >= len(r.Bits) { return false }
	r.Bits[fd/32] |= 1 << (uint(fd)%32)
	tv := syscall.NsecToTimeval(int64(timeoutMs)*1e6)
	err := syscall.Select(fd+1, &r, nil, nil, &tv)
	return err == nil && r.Bits[fd/32]&(1<<(uint(fd)%32)) != 0
}
