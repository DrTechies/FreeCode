package main

import "strings"

func (a *app) renderMain() string {
	var b strings.Builder
	b.WriteString(clr + home + cb(colBg))
	for y := 0; y < a.h; y++ {
		b.WriteString(at(0, y) + strings.Repeat(" ", a.w))
	}

	// Migrate the stale model label persisted by older builds. Normal (non -l)
	// startup should never show the old Sonnet placeholder.
	if a.model == "" || strings.Contains(strings.ToLower(a.model), "sonnet") {
		a.model = "Opus 4.6"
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
	modelDisplay := a.model
	b.WriteString(at(14, 0) + cb(colPanel) + cf(colText) + modelDisplay + reset + cb(colPanel) + cf(colDim) + " (" + a.effort + ")" + reset)
	right := loc
	b.WriteString(at(a.w-visLen(right)-2, 0) + cb(colPanel) + cf(colDim) + right + reset)

	sideW := 28
	if a.w < 80 {
		sideW = a.w / 3
		if sideW < 16 {
			sideW = 16
		}
		if sideW > a.w-22 {
			sideW = a.w - 22
		}
	}
	chatX := sideW + 1
	chatW := a.w - chatX
	bodyH := a.h - 4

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

	b.WriteString(boxPanel(chatX, 1, chatW, bodyH, "chat"))
	maxLines := bodyH - 2
	if maxLines < 1 {
		maxLines = 1
	}
	innerW := chatW - 4
	if innerW < 1 {
		innerW = 1
	}

	// Build a viewport from wrapped visual rows, not one row per message.
	chatRows := make([]chatRenderLine, 0, len(a.msgs)*2)
	for msgIndex, m := range a.msgs {
		col := colText
		prefix := "you  "
		pre := bold + cf(colAccent2)
		switch m.kind {
		case mkSys:
			col, prefix, pre = colDim, "sys  ", cf(colDim)
		case mkErr:
			col, prefix, pre = colErr, "err  ", bold+cf(colErr)
		case mkAI:
			col, prefix, pre = colText, "freecode  ", bold+cf(colText)
		}

		messageText := m.text
		if a.animationActive && msgIndex == a.animatedMsg && (m.kind == mkUser || m.kind == mkAI) {
			messageText = a.animatedText
		}
		wrapped := wrapChatText(renderMarkdownTerminal(messageText), innerW-visLen(prefix))
		for lineIndex, line := range wrapped {
			rowPrefix, prefixStyle := prefix, pre
			if lineIndex > 0 {
				rowPrefix = strings.Repeat(" ", visLen(prefix))
				prefixStyle = ""
			}
			chatRows = append(chatRows, chatRenderLine{
				prefix: rowPrefix, prefixStyle: prefixStyle, text: line, color: col,
			})
		}
	}

	visibleLimit := maxLines
	if a.busy && visibleLimit > 1 {
		visibleLimit--
	}
	startRow := len(chatRows) - visibleLimit
	if startRow < 0 {
		startRow = 0
	}
	visibleRows := chatRows[startRow:]
	for i, row := range visibleRows {
		y := 2 + i
		used := visLen(row.prefix) + visLen(row.text)
		b.WriteString(at(chatX+2, y) + cb(colPanel))
		if row.prefixStyle != "" {
			b.WriteString(row.prefixStyle)
		}
		b.WriteString(row.prefix + reset + cb(colPanel) + cf(row.color) + row.text)
		b.WriteString(strings.Repeat(" ", max0(innerW-used)) + reset)
	}
	if a.busy {
		y := 2 + len(visibleRows)
		if y <= bodyH-1 {
			label := a.busyLabel
			if label == "" { label = "Working..." }
			b.WriteString(rowPlain(chatX+2, y, innerW, label, colAccent, colPanel))
		}
	}
	if len(a.msgs) == 0 {
		hint := "type a message and hit enter — ctrl+p for commands, ctrl+o to change model"
		b.WriteString(rowPlain(chatX+2, 2, chatW-4, hint, colDim, colPanel))
	}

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

	hint := " tab projects · ctrl+p commands · ctrl+o model · ctrl+a attach · ctrl+t terminal · ctrl+q quit"
	hintCol := colDim
	if a.status != "" {
		hint = " " + a.status
		hintCol = colAccent2
	}
	b.WriteString(at(0, a.h-1) + cb(colBg) + cf(hintCol) + pad(hint, a.w) + reset)

	if a.perm == permAsking { b.WriteString(a.renderPermission()) }
	if a.paletteOpen { b.WriteString(a.renderPalette()) }
	if a.projOpen { b.WriteString(a.renderProjects()) }
	if a.modelOpen { b.WriteString(a.renderModel()) }
	if a.modelListOpen { b.WriteString(a.renderModelList()) }
	if a.effortOpen { b.WriteString(a.renderEffort()) }
	if a.attachOpen { b.WriteString(a.renderAttach()) }
	if a.dsOpen { b.WriteString(a.renderDS()) }
	if a.plugOpen { b.WriteString(a.renderPlugins()) }
	if a.toolsOpen { b.WriteString(a.renderTools()) }
	if a.terminalOpen { b.WriteString(a.renderTerminal()) }
	return b.String()
}

func (a *app) renderTools() string {
	n := len(loadedTools)
	if n == 0 { n = 1 }
	w, h, x := a.w-20, n+4, 10
	y := (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "agent tools (registered)"))
	if len(loadedTools) == 0 {
		b.WriteString(rowPlain(x+2, y+1, w-4, "no tool specs found under agent/tools/", colDim, colCard))
	}
	for i, t := range loadedTools {
		row := t.Name + "  —  " + t.Description
		if visLen(row) > w-4 { row = row[:w-4] }
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.toolSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "esc: close", colDim, colCard))
	return b.String()
}

type chatRenderLine struct {
	prefix      string
	prefixStyle string
	text        string
	color       [3]int
}

// wrapChatText wraps paragraphs to a fixed rune width and breaks long tokens,
// keeping every rendered chat row inside the chat panel.
func wrapChatText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	paragraphs := strings.Split(text, "\n")
	var rows []string
	for _, paragraph := range paragraphs {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			rows = append(rows, "")
			continue
		}
		line := ""
		for _, word := range words {
			runes := []rune(word)
			for len(runes) > 0 {
				separator := 0
				if line != "" {
					separator = 1
				}
				room := width - visLen(line) - separator
				if room <= 0 {
					rows = append(rows, line)
					line = ""
					continue
				}
				take := len(runes)
				if take > room {
					take = room
				}
				piece := string(runes[:take])
				if line != "" {
					line += " "
				}
				line += piece
				runes = runes[take:]
				if len(runes) > 0 {
					rows = append(rows, line)
					line = ""
				}
			}
		}
		if line != "" {
			rows = append(rows, line)
		}
	}
	if len(rows) == 0 {
		return []string{""}
	}
	return rows
}

func max0(n int) int {
	if n < 0 { return 0 }
	return n
}

func listRow(x, y, w int, text string, selected bool) string {
	if selected { return pill(x, y, w, text) }
	return rowPlain(x, y, w, "  "+text, colText, colCard)
}

func (a *app) renderPermission() string {
	w, h := 64, 8
	x, y := (a.w-w)/2, (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "permission"))
	b.WriteString(rowPlain(x+2, y+1, w-4, "FreeCode will contact Ollama and may execute project tools (bash/file/network).", colText, colCard))
	opts := []string{"1  Yes", "2  Yes, and don't ask again this session", "3  No"}
	for i, o := range opts { b.WriteString(rowPlain(x+2, y+3+i, w-4, o, colAccent2, colCard)) }
	return b.String()
}

func (a *app) renderPalette() string {
	w := 44
	h := len(cmds()) + 2
	x, y := (a.w-w)/2, (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "commands"))
	for i, c := range cmds() { b.WriteString(listRow(x+1, y+1+i, w-2, c.name, i == a.paletteSel)) }
	return b.String()
}

func (a *app) renderProjects() string {
	w, h, x, y := a.w-10, a.h-6, 5, 3
	title := "projects: " + a.projRoot
	if a.projAttach { title = "attach a file: " + a.projRoot }
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, title))
	for i, e := range a.projEnts {
		if i >= h-2 { break }
		b.WriteString(listRow(x+1, y+1+i, w-2, e, i == a.projSel))
	}
	footer := "enter: open dir · s: select as project · esc: close"
	if a.projAttach { footer = "enter: open dir / attach file · esc: close" }
	b.WriteString(rowPlain(x+2, y+h-1, w-4, footer, colDim, colCard))
	return b.String()
}

func (a *app) renderModel() string {
	w, h := 46, 6
	x, y := (a.w-w)/2, (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "model"))
	b.WriteString(rowPlain(x+2, y+1, w-4, a.model, colText, colCard))
	b.WriteString(at(x+w-4, y+1) + cb(colCard) + bold + cf(colOk) + "✓" + reset)
	rows := []string{"Effort         " + a.effort, "More models"}
	for i, r := range rows { b.WriteString(listRow(x+1, y+3+i, w-2, r, i == a.modelSel)) }
	return b.String()
}

func (a *app) renderModelList() string {
	w, h, x, y := a.w-16, a.h-6, 8, 3
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "models"))
	for i, m := range modelList {
		if i >= h-2 { break }
		row := m.name
		if m.name == a.model { row += "  ✓" }
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.listSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: select · esc: back", colDim, colCard))
	return b.String()
}

func (a *app) renderEffort() string {
	w, h := 44, len(effortList)+4
	x, y := (a.w-w)/2, (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "effort"))
	for i, e := range effortList {
		row := e
		if e == "Medium" { row += "  (recommended)" }
		if e == a.effort { row += "  ✓" }
		b.WriteString(listRow(x+1, y+1+i, w-2, row, i == a.effortSel))
	}
	b.WriteString(rowPlain(x+2, y+h-2, w-4, "reasoning summaries: brief approach, not private thought traces", colDim, colCard))
	return b.String()
}

func (a *app) renderAttach() string {
	w, h := 42, len(attachItems)+2
	x, y := (a.w-w)/2, a.h-h-4
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "+"))
	for i, it := range attachItems { b.WriteString(listRow(x+1, y+1+i, w-2, it, i == a.attachSel)) }
	return b.String()
}

func (a *app) renderDS() string {
	w, h, x := a.w-20, len(a.dsItems)+3, 10
	y := (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "design system"))
	for i, d := range a.dsItems { b.WriteString(listRow(x+1, y+1+i, w-2, d.Name+"  —  "+d.Desc, i == a.dsSel)) }
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: apply accent color · esc: close", colDim, colCard))
	return b.String()
}

func (a *app) renderPlugins() string {
	w, h, x := a.w-20, len(a.plugItems)+3, 10
	y := (a.h-h)/2
	var b strings.Builder
	b.WriteString(boxCard(x, y, w, h, "plugins"))
	for i, p := range a.plugItems {
		mark := "✗"
		if p.Enabled { mark = "✓" }
		b.WriteString(listRow(x+1, y+1+i, w-2, mark+"  "+p.Name+"  —  "+p.Desc, i == a.plugSel))
	}
	b.WriteString(rowPlain(x+2, y+h-1, w-4, "enter: toggle · esc: close", colDim, colCard))
	return b.String()
}
