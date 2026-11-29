//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
)

const (
	enableProcessedInput = 0x0001
	enableLineInput = 0x0002
	enableEchoInput = 0x0004
	enableVirtualTerminalInput = 0x0200
	enableVirtualTerminalProcessing = 0x0004
	waitObject0 = 0
	waitTimeout = 258
)

type coord struct { X, Y int16 }
type smallRect struct { Left, Top, Right, Bottom int16 }
type consoleScreenBufferInfo struct {
	Size coord
	CursorPosition coord
	Attributes uint16
	Window smallRect
	MaximumWindowSize coord
}

var savedInputMode uint32
var savedOutputMode uint32
var inputModeSaved bool
var outputModeSaved bool

func consoleMode(handle syscall.Handle) (uint32, bool) {
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode)))
	return mode, r != 0
}

func terminalRaw() {
	in := syscall.Handle(syscall.Stdin)
	out := syscall.Handle(syscall.Stdout)
	if mode, ok := consoleMode(in); ok {
		savedInputMode, inputModeSaved = mode, true
		mode &^= enableLineInput | enableEchoInput | enableProcessedInput
		mode |= enableVirtualTerminalInput
		procSetConsoleMode.Call(uintptr(in), uintptr(mode))
	}
	if mode, ok := consoleMode(out); ok {
		savedOutputMode, outputModeSaved = mode, true
		procSetConsoleMode.Call(uintptr(out), uintptr(mode|enableVirtualTerminalProcessing))
	}
}

func terminalRestore() {
	if inputModeSaved { procSetConsoleMode.Call(uintptr(syscall.Stdin), uintptr(savedInputMode)); inputModeSaved = false }
	if outputModeSaved { procSetConsoleMode.Call(uintptr(syscall.Stdout), uintptr(savedOutputMode)); outputModeSaved = false }
}

func terminalSize() (int, int) {
	var info consoleScreenBufferInfo
	r, _, _ := procGetConsoleScreenBufferInfo.Call(uintptr(syscall.Stdout), uintptr(unsafe.Pointer(&info)))
	if r == 0 { return 80, 24 }
	w := int(info.Window.Right-info.Window.Left+1)
	h := int(info.Window.Bottom-info.Window.Top+1)
	if w <= 0 || h <= 0 { return 80, 24 }
	return w, h
}

func stdinHasMore(fd, timeoutMs int) bool {
	wait := uint32(timeoutMs)
	if wait > uint32((1<<31)-1) { wait = uint32((1<<31)-1) }
	r, _, _ := procWaitForSingleObject.Call(uintptr(syscall.Stdin), uintptr(wait))
	return r == waitObject0
}

var _ = time.Millisecond
