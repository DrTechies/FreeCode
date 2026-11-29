package main

type cmd struct {
	name string
	run  func(a *app)
}

func cmds() []cmd {
	return []cmd{
		{"new session", func(a *app) {
			s := newSession(a.cwd)
			a.sessions = append([]session{s}, a.sessions...)
			saveSessions(a.sessions)
			a.curSess = 0
			a.msgs = nil
			a.status = "new session started"
		}},
		{"open projects", func(a *app) { a.openProjects() }},
		{"toggle always-allow agent", func(a *app) {
			a.permAlwaysYes = !a.permAlwaysYes
			savePermAlways(a.permAlwaysYes)
			if a.permAlwaysYes {
				a.status = "agent calls will auto-approve"
			} else {
				a.status = "agent calls will ask permission"
			}
		}},
		{"view tools", func(a *app) { a.openTools() }},
		{"clear chat", func(a *app) { a.msgs = nil }},
		{"quit", func(a *app) { a.quit = true }},
	}
}

func (a *app) paletteMove(d int) {
	n := len(cmds())
	a.paletteSel += d
	if a.paletteSel < 0 {
		a.paletteSel = n - 1
	}
	if a.paletteSel >= n {
		a.paletteSel = 0
	}
}

func (a *app) paletteRun() {
	c := cmds()
	if a.paletteSel >= 0 && a.paletteSel < len(c) {
		c[a.paletteSel].run(a)
	}
	a.paletteOpen = false
}
