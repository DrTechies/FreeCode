package main

type modelEntry struct {
	name string
	tag  string // plan tag shown next to the name, "" if already available
}

var modelList = []modelEntry{
	{"Fable 5.2", "Pro, Max, or Ultra"},
	{"Opus 5.5", "Pro"},
	{"Sonnet 5.5", ""},
	{"Haiku 5.5", ""},
	{"Fable 5.1", "Pro, Max, or Ultra"},
	{"Fable 5", "Pro, Max, or Ultra"},
	{"Opus 5", "Pro"},
	{"Opus 4.8", "Pro"},
	{"Opus 4.7", "Pro"},
	{"Opus 4.6", "Pro"},
}

var effortList = []string{"Low", "Medium", "High", "Extra", "Max"}

func (a *app) openModel() {
	a.modelOpen = true
	a.modelSel = 0
	if a.model == "" {
		a.model = "Sonnet 5"
	}
	if a.effort == "" {
		a.effort = "Medium"
	}
}

// compact menu rows: 0 = effort, 1 = more models
func (a *app) modelMove(d int) {
	a.modelSel += d
	if a.modelSel < 0 {
		a.modelSel = 0
	}
	if a.modelSel > 1 {
		a.modelSel = 1
	}
}

func (a *app) modelEnter() {
	if a.modelSel == 0 {
		a.effortOpen = true
		efSel := 0
		for i, e := range effortList {
			if e == a.effort {
				efSel = i
			}
		}
		a.effortSel = efSel
		return
	}
	a.listSel = 0
	a.modelListOpen = true
}

func (a *app) listMove(d int) {
	a.listSel += d
	if a.listSel < 0 {
		a.listSel = 0
	}
	if a.listSel >= len(modelList) {
		a.listSel = len(modelList) - 1
	}
}

func (a *app) listEnter() {
	m := modelList[a.listSel]
	if m.tag != "" {
		a.status = m.name + " needs " + m.tag + " — upgrade required (stub, not wired up)"
		return
	}
	a.model = m.name
	a.modelListOpen = false
	a.modelOpen = false
	a.status = "model set to " + m.name
}

func (a *app) effortMove(d int) {
	a.effortSel += d
	if a.effortSel < 0 {
		a.effortSel = 0
	}
	if a.effortSel >= len(effortList) {
		a.effortSel = len(effortList) - 1
	}
}

func (a *app) effortEnter() {
	a.effort = effortList[a.effortSel]
	a.effortOpen = false
	a.modelOpen = false
	a.status = "effort set to " + a.effort
}
