package main

import "time"

type screen int

const (
	scrSplash screen = iota
	scrMain
)

type msgKind int

const (
	mkUser msgKind = iota
	mkSys
	mkErr
	mkAI
)

type chatMsg struct {
	kind msgKind
	text string
	ts   time.Time
}

type session struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
}

type permState int

const (
	permNone permState = iota
	permAsking
	permGranted
	permDenied
	permAlways
)

type app struct {
	t    *term
	w, h int
	scr  screen
	quit bool

	sessions []session
	curSess  int

	msgs  []chatMsg
	input string
	animatedText string
	animatedMsg int
	animationActive bool
	busy bool
	busyLabel string
	thinkingFrame int

	paletteOpen bool
	paletteSel  int

	projOpen   bool
	projRoot   string
	projSel    int
	projEnts   []string
	projAttach bool

	perm          permState
	permAlwaysYes bool
	permQueue     []permReq
	status        string

	cwd string

	modelOpen     bool
	modelSel      int
	modelListOpen bool
	listSel       int
	effortOpen    bool
	effortSel     int
	model         string
	effort        string
	thinking      bool

	attachOpen bool
	attachSel  int
	dsOpen     bool
	dsItems    []dsEntry
	dsSel      int
	plugOpen   bool
	plugItems  []plugEntry
	plugSel    int

	mic     bool
	recPath string
	voice   *voice

	deps  depStatus
	frame int

	toolsOpen bool
	toolSel   int

	terminalOpen bool
	terminalSel int
	terminalLog []terminalEntry
}

type permReq struct {
	tool string
	desc string
}

type dsEntry struct {
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Colors []string `json:"colors"`
}

type plugEntry struct {
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Enabled bool   `json:"enabled"`
}

type depStatus struct {
	checked bool
	missing []string
	note    string
}
