package main

// stub: no backend wired up yet. always answers 404. still logs the
// attempt to logs/tools.log like a real tool call would, so the
// permission + logging plumbing is exercised even with nothing behind it.
func (a *app) runAgent() {
	logTool("agent.contact", "contacting agent backend", "pending")
	a.msgs = append(a.msgs, chatMsg{kind: mkErr, text: "404 AGENT NOT FOUND"})
	a.msgs = append(a.msgs, chatMsg{kind: mkSys, text: "no agent backend is configured for this session. wire one up in agent.go"})
	logTool("agent.contact", "contacting agent backend", "404 not found")
	a.touchSession()
}
