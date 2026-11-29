//go:build linux

package main

import (
	"os/exec"
	"syscall"
)

func terminalRaw() {
	c := exec.Command("stty", "-F", "/dev/tty", "raw", "-echo")
	c.Stdin = nil
	_ = c.Run()
}
func terminalRestore() {
	c := exec.Command("stty", "-F", "/dev/tty", "sane")
	_ = c.Run()
}
func terminalSize() (int, int) {
	out, err := exec.Command("stty", "-F", "/dev/tty", "size").Output()
	w, h := 80, 24
	if err == nil { var gw, gh int; if _, e := fmt.Sscanf(string(out), "%d %d", &gh, &gw); e == nil { if gw > 0 { w=gw }; if gh > 0 { h=gh } } }
	return w, h
}
func stdinHasMore(fd, timeoutMs int) bool {
	var r syscall.FdSet
	if fd < 0 || fd/64 >= len(r.Bits) { return false }
	r.Bits[fd/64] |= 1 << (uint(fd)%64)
	tv := syscall.NsecToTimeval(int64(timeoutMs)*1e6)
	n, err := syscall.Select(fd+1, &r, nil, nil, &tv)
	return err == nil && n > 0
}
