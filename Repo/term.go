package main

import (
	"bufio"
	"fmt"
	"os"
)

type term struct {
	in  *bufio.Reader
	out *os.File
}

func newTerm() *term {
	return &term{in: bufio.NewReader(os.Stdin), out: os.Stdout}
}

func (t *term) raw() { terminalRaw() }
func (t *term) restore() { terminalRestore() }

func (t *term) size() (int, int) {
	w, h := terminalSize()
	if w < 40 { w = 40 }
	if h < 15 { h = 15 }
	return w, h
}

// hasMore distinguishes a lone Escape key from a multi-byte VT sequence.
func (t *term) hasMore(timeoutMs int) bool {
	if t.in.Buffered() > 0 { return true }
	return stdinHasMore(int(os.Stdin.Fd()), timeoutMs)
}

func (t *term) readKey() string {
	if t.in.Buffered() == 0 && !t.hasMore(100) { return "" }
	b, err := t.in.ReadByte()
	if err != nil { return "" }
	if b == 27 {
		if !t.hasMore(25) { return "esc" }
		b2, err2 := t.in.ReadByte()
		if err2 != nil { return "esc" }
		if b2 == '[' {
			if !t.hasMore(25) { return "esc" }
			b3, _ := t.in.ReadByte()
			switch b3 {
			case 'A': return "up"
			case 'B': return "down"
			case 'C': return "right"
			case 'D': return "left"
			}
			return "esc"
		}
		return "esc"
	}
	switch b {
	case 13, 10: return "enter"
	case 127, 8: return "backspace"
	case 9: return "tab"
	case 16: return "ctrl+p"
	case 3: return "ctrl+c"
	case 17: return "ctrl+q"
	case 2: return "ctrl+b"
	case 15: return "ctrl+o"
	case 1: return "ctrl+a"
	case 21: return "ctrl+u"
	case 18: return "ctrl+r"
	case 20: return "ctrl+t"
	case 22: return "ctrl+v"
	}
	if b >= 32 && b < 127 { return string(rune(b)) }
	return ""
}

func (t *term) flush(s string) { fmt.Fprint(t.out, s) }

const (
	clr = "\x1b[2J"
	home = "\x1b[H"
	hideCur = "\x1b[?25l"
	showCur = "\x1b[?25h"
	altOn = "\x1b[?1049h"
	altOff = "\x1b[?1049l"
	reset = "\x1b[0m"
	bold = "\x1b[1m"
	dim = "\x1b[2m"
)

func fg(r, g, b int) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b) }
func bg(r, g, b int) string { return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b) }
func at(x, y int) string { return fmt.Sprintf("\x1b[%d;%dH", y+1, x+1) }
