package main

var attachItems = []string{"Upload or add files  (ctrl+u)", "Design system", "Plugins"}

func (a *app) openAttach() {
	a.attachOpen = true
	a.attachSel = 0
}

func (a *app) attachMove(d int) {
	a.attachSel += d
	if a.attachSel < 0 {
		a.attachSel = 0
	}
	if a.attachSel >= len(attachItems) {
		a.attachSel = len(attachItems) - 1
	}
}

func (a *app) attachEnter() {
	a.attachOpen = false
	switch a.attachSel {
	case 0:
		a.openAttachBrowser()
	case 1:
		a.dsItems = menuDesignSystems()
		a.dsSel = 0
		a.dsOpen = true
	case 2:
		a.plugItems = menuPlugins()
		a.plugSel = 0
		a.plugOpen = true
	}
}

func (a *app) dsMove(d int) {
	a.dsSel += d
	if a.dsSel < 0 {
		a.dsSel = 0
	}
	if a.dsSel >= len(a.dsItems) {
		a.dsSel = len(a.dsItems) - 1
	}
}

func (a *app) dsEnter() {
	if len(a.dsItems) == 0 {
		a.dsOpen = false
		return
	}
	d := a.dsItems[a.dsSel]
	colAccent = hexToRGB(d.Colors[0])
	a.status = "design system: " + d.Name
	a.dsOpen = false
}

func (a *app) plugMove(d int) {
	a.plugSel += d
	if a.plugSel < 0 {
		a.plugSel = 0
	}
	if a.plugSel >= len(a.plugItems) {
		a.plugSel = len(a.plugItems) - 1
	}
}

func (a *app) plugToggle() {
	if len(a.plugItems) == 0 {
		return
	}
	a.plugItems[a.plugSel].Enabled = !a.plugItems[a.plugSel].Enabled
	a.status = a.plugItems[a.plugSel].Name + ": " + onoff(a.plugItems[a.plugSel].Enabled)
}

func onoff(b bool) string {
	if b {
		return "enabled"
	}
	return "disabled"
}

func hexToRGB(h string) [3]int {
	if len(h) != 7 || h[0] != '#' {
		return colAccent
	}
	var r, g, b int
	for i, c := range []int{1, 3, 5} {
		v := 0
		for _, ch := range h[c : c+2] {
			v *= 16
			switch {
			case ch >= '0' && ch <= '9':
				v += int(ch - '0')
			case ch >= 'a' && ch <= 'f':
				v += int(ch-'a') + 10
			case ch >= 'A' && ch <= 'F':
				v += int(ch-'A') + 10
			}
		}
		switch i {
		case 0:
			r = v
		case 1:
			g = v
		case 2:
			b = v
		}
	}
	return [3]int{r, g, b}
}
