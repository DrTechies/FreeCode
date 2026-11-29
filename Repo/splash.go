package main

import (
	"strings"
)

func visLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

func centerX(s string, w int) int {
	l := visLen(s)
	x := (w - l) / 2
	if x < 0 {
		x = 0
	}
	return x
}

func (a *app) renderSplash() string {
	var b strings.Builder
	b.WriteString(clr + home + cb(colBg))
	for y := 0; y < a.h; y++ {
		b.WriteString(at(0, y) + strings.Repeat(" ", a.w))
	}
	topY := a.h/2 - 9
	if topY < 0 {
		topY = 0
	}
	mc := pulseColor(a.frame)
	for i, l := range mascot {
		b.WriteString(at(centerX(l, a.w), topY+i) + cf(mc) + bold + l + reset + cb(colBg))
	}
	wy := topY + len(mascot) + 1
	for i, l := range wordmark {
		b.WriteString(at(centerX(l, a.w), wy+i) + cf(colText) + bold + l + reset + cb(colBg))
	}
	ruleW := visLen(wordmark[0])
	rule := strings.Repeat("─", ruleW)
	b.WriteString(at(centerX(rule, a.w), wy+len(wordmark)) + cf(colAccent) + rule + reset + cb(colBg))
	sub := "claude-code-themed agent shell  ·  v0.3.0"
	b.WriteString(at(centerX(sub, a.w), wy+len(wordmark)+2) + cf(colDim) + sub + reset + cb(colBg))
	hint := "press enter to continue"
	if a.frame/6%2 == 0 {
		hint = "▸ " + hint + " ◂"
	} else {
		hint = "  " + hint + "  "
	}
	b.WriteString(at(centerX(hint, a.w), a.h-3) + bold + cf(colAccent) + hint + reset + cb(colBg))
	return b.String()
}

// pulses the mascot color between the accent and a lighter highlight
func pulseColor(frame int) [3]int {
	t := float64(frame%40) / 40.0
	if t > 0.5 {
		t = 1 - t
	}
	t *= 2
	return lerp(colAccent, colAccent2, t)
}

func lerp(a, c [3]int, t float64) [3]int {
	return [3]int{
		a[0] + int(float64(c[0]-a[0])*t),
		a[1] + int(float64(c[1]-a[1])*t),
		a[2] + int(float64(c[2]-a[2])*t),
	}
}

func pad(s string, w int) string {
	l := visLen(s)
	if l >= w {
		r := []rune(s)
		return string(r[:w])
	}
	return s + strings.Repeat(" ", w-l)
}

// passive panel: dim border, subtle panel fill -- used for the always-on
// sidebar/chat boxes that sit flush in the main layout
func boxPanel(x, y, w, h int, title string) string {
	return drawBox(x, y, w, h, title, colBorder, colPanel, false)
}

// floating card: accent border, lighter fill, drop shadow -- used for every
// overlay/dialog so it visually pops off the void background behind it
func boxCard(x, y, w, h int, title string) string {
	return drawBox(x, y, w, h, title, colAccent, colCard, true)
}

func drawBox(x, y, w, h int, title string, border, fill [3]int, shadow bool) string {
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	var b strings.Builder
	if shadow {
		sh := cb(colShadow)
		for i := 1; i <= h; i++ {
			b.WriteString(at(x+2, y+i) + sh + strings.Repeat(" ", w) + reset)
		}
	}
	bc := cf(border)
	bg_ := cb(fill)
	b.WriteString(at(x, y) + bg_ + bc + "╭" + strings.Repeat("─", w-2) + "╮" + reset)
	if title != "" {
		t := " " + title + " "
		b.WriteString(at(x+2, y) + bg_ + bold + cf(colText) + t + reset)
	}
	for i := 1; i < h-1; i++ {
		b.WriteString(at(x, y+i) + bg_ + bc + "│" + reset + bg_ + strings.Repeat(" ", w-2) + bc + "│" + reset)
	}
	b.WriteString(at(x, y+h-1) + bg_ + bc + "╰" + strings.Repeat("─", w-2) + "╯" + reset)
	return b.String()
}

// a selected-row "pill": accent background fill behind the text instead of
// just colored text, so the current selection actually reads as selected
func pill(x, y, w int, text string) string {
	return at(x, y) + cb(colAccent) + bold + fg(20, 16, 14) + pad(" "+text, w) + reset
}

func rowPlain(x, y, w int, text string, fgc [3]int, bgc [3]int) string {
	return at(x, y) + cb(bgc) + cf(fgc) + pad(text, w) + reset
}
