package main

// called when user submits a chat message, before any agent contact
func (a *app) requestPermission() {
	if a.permAlwaysYes {
		logTool("agent.contact", "auto-allowed (always-allow is on)", "granted")
		a.runAgent()
		return
	}
	a.perm = permAsking
}

// 1 = yes once, 2 = yes don't ask again this session, 3 = no
func (a *app) permChoose(n int) {
	switch n {
	case 1:
		a.perm = permNone
		logTool("agent.contact", "user granted (once)", "granted")
		a.runAgent()
	case 2:
		a.permAlwaysYes = true
		savePermAlways(true)
		a.perm = permNone
		logTool("agent.contact", "user granted (always, saved to perm/)", "granted")
		a.runAgent()
	case 3:
		a.perm = permNone
		logTool("agent.contact", "user denied", "denied")
		a.msgs = append(a.msgs, chatMsg{kind: mkErr, text: "permission denied: agent was not contacted"})
	}
}
