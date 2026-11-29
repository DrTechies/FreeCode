//go:build windows

package main

// Windows does not use the POSIX select/fd-set interface. The current
// terminal implementation falls back to blocking stdin reads on Windows.
func stdinHasMore(fd, timeoutMs int) bool {
	return true
}

func sttyDeviceFlag() string { return "-F" }
