package main

import (
	"os"
	"path/filepath"
	"sort"
)

func listDir(p string) []string {
	ents, err := os.ReadDir(p)
	if err != nil {
		return []string{}
	}
	var dirs, files []string
	for _, e := range ents {
		if e.Name()[0] == '.' {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e.Name()+"/")
		} else {
			files = append(files, e.Name())
		}
	}
	sort.Strings(dirs)
	sort.Strings(files)
	out := []string{".."}
	out = append(out, dirs...)
	out = append(out, files...)
	return out
}

func (a *app) openProjects() {
	a.projOpen = true
	a.projAttach = false
	if a.projRoot == "" {
		a.projRoot, _ = os.Getwd()
	}
	a.projEnts = listDir(a.projRoot)
	a.projSel = 0
}

func (a *app) openAttachBrowser() {
	a.openProjects()
	a.projAttach = true
}

func (a *app) projMove(d int) {
	a.projSel += d
	if a.projSel < 0 {
		a.projSel = 0
	}
	if a.projSel >= len(a.projEnts) {
		a.projSel = len(a.projEnts) - 1
	}
}

func (a *app) projEnter() {
	if len(a.projEnts) == 0 {
		return
	}
	sel := a.projEnts[a.projSel]
	if sel == ".." {
		a.projRoot = filepath.Dir(a.projRoot)
		a.projEnts = listDir(a.projRoot)
		a.projSel = 0
		return
	}
	if sel[len(sel)-1] == '/' {
		a.projRoot = filepath.Join(a.projRoot, sel[:len(sel)-1])
		a.projEnts = listDir(a.projRoot)
		a.projSel = 0
	} else if a.projAttach {
		a.input += "[file: " + filepath.Join(a.projRoot, sel) + "] "
		a.projOpen = false
	}
}

func (a *app) projSelect() {
	a.cwd = a.projRoot
	a.projOpen = false
	a.status = "project set: " + a.cwd
	a.msgs = append(a.msgs, chatMsg{kind: mkSys, text: "switched project to " + a.cwd})
}
