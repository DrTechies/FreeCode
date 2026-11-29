package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

type voice struct {
	cmd    *exec.Cmd
	in     *bufio.Writer
	out    chan string
	ok     bool
	recing bool
}

func startVoice() *voice {
	py := "python3"
	if _, err := exec.LookPath(py); err != nil {
		py = "python"
	}
	script := sidecarPath("voice.py")
	cmd := exec.Command(py, script)
	stdin, err1 := cmd.StdinPipe()
	stdout, err2 := cmd.StdoutPipe()
	if err1 != nil || err2 != nil {
		return &voice{ok: false, out: make(chan string)}
	}
	if err := cmd.Start(); err != nil {
		return &voice{ok: false, out: make(chan string)}
	}
	v := &voice{cmd: cmd, in: bufio.NewWriter(stdin), out: make(chan string, 16), ok: true}
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			v.out <- sc.Text()
		}
	}()
	return v
}

func (v *voice) send(s string) {
	if !v.ok {
		return
	}
	fmt.Fprintln(v.in, s)
	v.in.Flush()
}

func (v *voice) checkDeps()            { v.send("CHECK") }
func (v *voice) install(pkgs []string) { v.send("INSTALL " + strings.Join(pkgs, ",")) }
func (v *voice) say(text string)       { v.send("SAY " + text) }
func (v *voice) recStart(path string)  { v.send("REC_START " + path) }
func (v *voice) recStop()              { v.send("REC_STOP") }
func (v *voice) quit()                 { v.send("QUIT") }
