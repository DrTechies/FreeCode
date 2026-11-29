package main

import "strings"

func (a *app) renderMain() string {
	var b strings.Builder
	b.WriteString(clr + home + cb(colBg))
	for y := 0; y < a.h; y++ {
		b.WriteString(at(0, y) + strings.Repeat(" ", a.w))
	}

	// top status bar
	if a.model == "" {
		a.model = "Sonnet 5"
	}
	if a.effort == "" {
		a.effort = "Medium"
	}
	loc := a.cwd
	if loc == "" {
		loc = "(no project)"
	}
	b.WriteString(at(0, 0) + cb(colPanel) + pad("", a.w) + reset)
	b.WriteString(at(1, 0) + cb(colPanel) + bold + cf(colAccent) + " freecode " + reset)
	b.WriteString(at(12, 0) + cb(colPanel) + cf(colDim) + "│" + reset)
	b.WriteString(at(14, 0) + cb(colPanel) + cf(colText) + a.model + reset + cb(colPanel) + cf(colDim) + " (" + a.effort + ")" + reset)
	right := loc
	b.WriteString(at(a.w-visLen(right)-2, 0) + cb(colPanel) + cf(colDim) + right + reset)

	sideW := 28
	chatX := sideW + 1
	chatW := a.w - chatX
	bodyH := a.h - 4

	// sidebar
	b.WriteString(boxPanel(0, 1, sideW, bodyH, "sessions"))
	for i, s := range a.sessions {
		if i >= bodyH-2 {
			break
		}
		line := s.Title
		if len(line) > sideW-10 {
			line = line[:sideW-10]
		}
		ago := agoStr(s.Updated)
		row := line + strings.Repeat(" ", max0(sideW-6-visLen(line)-visLen(ago))) + ago
		if i == a.curSess {
			b.WriteString(pill(1, 2+i, sideW-2, row))
		} else {
			b.WriteString(rowPlain(1, 2+i, sideW-2, "  "+row, colText, colPanel))
		}
	}
	if len(a.sessions) == 0 {
		b.WriteString(rowPlain(2, 2, sideW-4, "no sessions yet", colDim, colPanel))
		b.WriteString(rowPlain(2, 3, sideW-4, "ctrl+p › new session", colDim, colPanel))
	}

	// chat pane
	b.WriteString(boxPanel(chatX, 1, chatW, bodyH, "chat"))
	maxLines := bodyH - 2
	start := 0
	if len(a.msgs) > maxLines {
		start = len(a.msgs) - maxLines
	}
	for i, m := range a.msgs[start:] {
		y := 2 + i
		x := chatX + 2
		w := chatW - 4
		col := colText
		prefix := "you  "
		pre := bold + cf(colAccent2)
		switch m.kind {
		case mkSys:
			col = colDim
			prefix = "sys  "
			pre = cf(colDim)
		case mkErr:
			col = colErr
			prefix = "err  "
			pre = bold + cf(colErr)
		}
		line := m.text
		if len(line) > w-5 {
			line = line[:w-5]
		}
		b.WriteString(at(x, y) + cb(colPanel) + pre + prefix + reset + cb(colPanel) + cf(col) + line + reset)
	}
	if len(a.msgs) == 0 {
		hint := "type a message and hit enter — ctrl+p for commands, ctrl+o to change model"
		b.WriteString(rowPlain(chatX+2, 2, chatW-4, hint, colDim, colPanel))
	}

	// input bar, with a small +/mic/call cluster on the right
	iy := a.h - 2
	b.WriteString(at(0, iy) + cb(colCard) + pad("", a.w) + reset)
	micMark, micCol := "○", cf(colDim)
	if a.mic {
		micMark, micCol = "●", bold+cf(colErr)
	}
	cluster := "[+]  " + micMark + " mic  ☎ call"
	cx := a.w - visLen(cluster) - 2
	b.WriteString(at(cx, iy) + cb(colCard) + cf(colDim) + "[+]  " + reset +
		cb(colCard) + micCol + micMark + " mic" + reset +
		cb(colCard) + cf(colDim) + "  ☎ call" + reset)
	inputW := cx - 3
	in := a.input
	if visLen(in) > inputW && inputW > 1 {
		in = in[visLen(in)-inputW:]
	}
	cursor := ""
	if a.frame/5%2 == 0 {
		cursor = cf(colAccent) + "█" + reset + cb(colCard)
	}
	b.WriteString(at(1, iy) + cb(colCard) + bold + cf(colAccent) + "› " + reset + cb(colCard) + cf(colText) + in + cursor)

	// hint bar
	hint := " tab projects · ctrl+p commands · ctrl+o model · ctrl+a attach · ctrl+q quit"
	hintCol := colDim
	if a.status != "" {
		hint = " " + a.status
		hintCol = colAccent2
	}
	b.WriteString(at(0, a.h-1) + cb(colBg) + cf(hintCol) + pad(hint, a.w) + reset)

	if a.perm == permAsking {
		b.WriteString(a.renderPermission())
	}
	if a.paletteOpen {
		b.WriteString(a.renderPalette())
	}
	if a.projOpen {
		b.WriteString(a.renderProjects())
	}
	if a.modelOpen {
		b.WriteString(a.renderModel())
	}
	if a.modelListOpen {
		b.WriteString(a.renderModelList())
	}
	if a.effortOpen {
		b.WriteString(a.renderEffort())
	}
	if a.attachOpen {
		b.WriteString(a.renderAttach())
	}
	if a.dsOpen {
		b.WriteString(a.renderDS())
	}
	if a.plugOpen {
		b.WriteString(a.renderPlugins())
	}
	if a.toolsOpen {
		b.WriteString(a.renderTools())
	}
	return b.String()
}

func (a *app) renderTools() string {
	n := len(loadedTools)
	if n == 0 {
		n = 1
	}
	w := a.w - 20
	h := n + 4
	x := 10
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "tools (read-only — for the agent backend, not for you)"))
	if len(loadedTools) == 0 {
		b.WriteString(rowPlain(x+2, y+1, w-4, "no tool specs found under agent/tools/", colDim, colCard))
	}
	for i, t := range loadedTools {
		row := t.Name + "  —  " + t.Description
		if visLen(row) > w-4 {
			row = row[:w-4]
		}
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.toolSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "esc: close", colDim, colCard))
	return b.String()
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// listRow draws one selectable row inside a card: a pill when selected,
// plain card-colored text otherwise.
func listRow(x, y, w int, text string, selected bool) string {
	if selected {
		return pill(x, y, w, text)
	}
	return rowPlain(x, y, w, "  "+text, colText, colCard)
}

func (a *app) renderPermission() string {
	w := 64
	h := 8
	x := (a.w - w) / 2
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "permission"))
	b.WriteString(rowPlain(x+2, y+1, w-4, "freecode wants to contact the agent backend", colText, colCard))
	opts := []string{
		"1  Yes",
		"2  Yes, and don't ask again this session",
		"3  No",
	}
	for i, o := range opts {
		b.WriteString(rowPlain(x+2, y+3+i, w-4, o, colAccent2, colCard))
	}
	return b.String()
}

func (a *app) renderPalette() string {
	w := 44
	h := len(cmds()) + 2
	x := (a.w - w) / 2
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "commands"))
	for i, c := range cmds() {
		b.WriteString(listRow(x+1, y+1+i, w-2, c.name, i == a.paletteSel))
	}
	return b.String()
}

func (a *app) renderProjects() string {
	w := a.w - 10
	h := a.h - 6
	x := 5
	y := 3
	var b strings.Builder
	title := "projects: " + a.projRoot
	if a.projAttach {
		title = "attach a file: " + a.projRoot
	}
	b.WriteString(boxCard(x, y, w, h, title))
	max := h - 2
	for i, e := range a.projEnts {
		if i >= max {
			break
		}
		b.WriteString(listRow(x+1, y+1+i, w-2, e, i == a.projSel))
	}
	footer := "enter: open dir · s: select as project · esc: close"
	if a.projAttach {
		footer = "enter: open dir / attach file · esc: close"
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, footer, colDim, colCard))
	return b.String()
}

func (a *app) renderModel() string {
	w := 46
	h := 6
	x := (a.w - w) / 2
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "model"))
	b.WriteString(rowPlain(x+2, y+1, w-4, a.model, colText, colCard))
	b.WriteString(at(x+w-4, y+1) + cb(colCard) + bold + cf(colOk) + "✓" + reset)
	rows := []string{"Effort         " + a.effort, "More models"}
	for i, r := range rows {
		b.WriteString(listRow(x+1, y+3+i, w-2, r, i == a.modelSel))
	}
	return b.String()
}

func (a *app) renderModelList() string {
	w := a.w - 16
	h := a.h - 6
	x := 8
	y := 3
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "all models"))
	max := h - 2
	for i, m := range modelList {
		if i >= max {
			break
		}
		row := m.name
		if m.tag != "" {
			row += "   " + m.tag + "   [upgrade]"
		}
		if m.name == a.model {
			row += "  ✓"
		}
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.listSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: select · esc: back", colDim, colCard))
	return b.String()
}

func (a *app) renderEffort() string {
	w := 44
	h := len(effortList) + 4
	x := (a.w - w) / 2
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "effort"))
	for i, e := range effortList {
		row := e
		if e == "Medium" {
			row += "  (recommended)"
		}
		if e == a.effort {
			row += "  ✓"
		}
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.effortSel))
	}
	thLine := "thinking: " + onoff(a.thinking) + "   (t to toggle)"
	b.WriteString(rowPlain(x+2, y+h-2, w-4, thLine, colDim, colCard))
	return b.String()
}

func (a *app) renderAttach() string {
	w := 42
	h := len(attachItems) + 2
	x := (a.w - w) / 2
	y := a.h - h - 4
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "+"))
	for i, it := range attachItems {
		b.WriteString(listRow(x+1, y+1+i, w-2, it, i == a.attachSel))
	}
	return b.String()
}

func (a *app) renderDS() string {
	w := a.w - 20
	h := len(a.dsItems) + 3
	x := 10
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "design system"))
	for i, d := range a.dsItems {
		row := d.Name + "  —  " + d.Desc
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.dsSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: apply accent color · esc: close", colDim, colCard))
	return b.String()
}

func (a *app) renderPlugins() string {
	w := a.w - 20
	h := len(a.plugItems) + 3
	x := 10
	y := (a.h - h) / 2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "plugins"))
	for i, p := range a.plugItems {
		mark := "✗"
		if p.Enabled {
			mark = "✓"
		}
		row := mark + "  " + p.Name + "  —  " + p.Desc
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.plugSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: toggle · esc: close", colDim, colCard))
	return b.String()
}
