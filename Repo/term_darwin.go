//go:build darwin

package main

import "syscall"

func stdinHasMore(fd, timeoutMs int) bool {
	var r syscall.FdSet
	if fd < 0 || fd/32 >= len(r.Bits) {
		return false
	}
	r.Bits[fd/32] |= 1 << (uint(fd) % 32)
	tv := syscall.NsecToTimeval(int64(timeoutMs) * 1e6)
	err := syscall.Select(fd+1, &r, nil, nil, &tv)
	return err == nil && r.Bits[fd/32]&(1<<(uint(fd)%32)) != 0
}

func sttyDeviceFlag() string { return "-f" }
