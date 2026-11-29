package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

type term struct {
	in  *bufio.Reader
	out *os.File
}

func newTerm() *term {
	return &term{in: bufio.NewReader(os.Stdin), out: os.Stdout}
}

func (t *term) raw() {
	c := exec.Command("stty", "-F", "/dev/tty", "raw", "-echo")
	c.Stdin = os.Stdin
	c.Run()
}

func (t *term) restore() {
	c := exec.Command("stty", "-F", "/dev/tty", "sane")
	c.Stdin = os.Stdin
	c.Run()
}

func (t *term) size() (int, int) {
	c := exec.Command("stty", "-F", "/dev/tty", "size")
	c.Stdin = os.Stdin
	out, err := c.Output()
	w, h := 80, 24
	if err == nil {
		var gw, gh int
		fmt.Sscanf(string(out), "%d %d", &gh, &gw)
		if gw > 0 {
			w = gw
		}
		if gh > 0 {
			h = gh
		}
	}
	if w < 40 {
		w = 40
	}
	if h < 15 {
		h = 15
	}
	return w, h
}

// true if another byte is already available without a real wait (buffered,
// or shows up on the fd within timeoutMs) -- used to tell a lone Esc
// keypress apart from the start of a multi-byte escape sequence
func (t *term) hasMore(timeoutMs int) bool {
	if t.in.Buffered() > 0 {
		return true
	}
	fd := int(os.Stdin.Fd())
	var r syscall.FdSet
	r.Bits[fd/64] |= 1 << (uint(fd) % 64)
	tv := syscall.NsecToTimeval(int64(timeoutMs) * 1e6)
	n, err := syscall.Select(fd+1, &r, nil, nil, &tv)
	return err == nil && n > 0
}

// reads one keypress, returns a key code string. returns "" on a ~100ms
// idle timeout too (not just on error), so the caller can use that tick to
// animate while waiting for the next keystroke.
func (t *term) readKey() string {
	if t.in.Buffered() == 0 && !t.hasMore(100) {
		return ""
	}
	b, err := t.in.ReadByte()
	if err != nil {
		return ""
	}
	if b == 27 { // ESC, or start of an escape sequence
		if !t.hasMore(25) {
			return "esc"
		}
		b2, err2 := t.in.ReadByte()
		if err2 != nil {
			return "esc"
		}
		if b2 == '[' {
			if !t.hasMore(25) {
				return "esc"
			}
			b3, _ := t.in.ReadByte()
			switch b3 {
			case 'A':
				return "up"
			case 'B':
				return "down"
			case 'C':
				return "right"
			case 'D':
				return "left"
			}
			return "esc"
		}
		return "esc"
	}
	switch b {
	case 13, 10:
		return "enter"
	case 127, 8:
		return "backspace"
	case 9:
		return "tab"
	case 16: // ctrl+p
		return "ctrl+p"
	case 3: // ctrl+c
		return "ctrl+c"
	case 17: // ctrl+q
		return "ctrl+q"
	case 2: // ctrl+b
		return "ctrl+b"
	case 15: // ctrl+o (model picker)
		return "ctrl+o"
	case 1: // ctrl+a (attach menu)
		return "ctrl+a"
	case 21: // ctrl+u (attach file browser directly)
		return "ctrl+u"
	case 18: // ctrl+r (mic toggle)
		return "ctrl+r"
	case 22: // ctrl+v (voice call)
		return "ctrl+v"
	}
	if b >= 32 && b < 127 {
		return string(rune(b))
	}
	return ""
}

func (t *term) flush(s string) {
	fmt.Fprint(t.out, s)
}

const (
	clr     = "\x1b[2J"
	home    = "\x1b[H"
	hideCur = "\x1b[?25l"
	showCur = "\x1b[?25h"
	altOn   = "\x1b[?1049h"
	altOff  = "\x1b[?1049l"
	reset   = "\x1b[0m"
	bold    = "\x1b[1m"
	dim     = "\x1b[2m"
)

func fg(r, g, b int) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b) }
func bg(r, g, b int) string { return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b) }
func at(x, y int) string    { return fmt.Sprintf("\x1b[%d;%dH", y+1, x+1) }
