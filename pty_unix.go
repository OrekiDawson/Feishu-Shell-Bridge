//go:build !windows

package main

import (
	"context"
	"github.com/creack/pty"
	"os"
	"os/exec"
	"strings"
	"time"
)

type PTY struct {
	cmd        *exec.Cmd
	file       *os.File
	shell, cwd string
}

func StartPTY(c Config) (PTY, error) {
	shell := c.Shell
	if shell == "" {
		shell = os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}
	}
	cwd := c.WorkingDir
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	cmd := exec.Command(shell)
	cmd.Dir = cwd
	cmd.Env = os.Environ()
	f, e := pty.Start(cmd)
	return PTY{cmd: cmd, file: f, shell: shell, cwd: cwd}, e
}
func (p PTY) Close() {
	if p.file != nil {
		_ = p.file.Close()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}
func (p PTY) PID() int {
	if p.cmd == nil || p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}
func (p PTY) Shell() string { return p.shell }
func (p PTY) CWD() string   { return p.cwd }
func (p PTY) Interrupt() error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Signal(os.Interrupt)
}
func (p PTY) EOF() error { _, e := p.file.Write([]byte{4}); return e }
func (p PTY) Write(ctx context.Context, input string, send func(string) error, batch, max int) error {
	if _, e := p.file.Write([]byte(input)); e != nil {
		return e
	}
	out := make([]byte, 4096)
	buf := ""
	timer := time.NewTimer(time.Duration(batch) * time.Millisecond)
	defer timer.Stop()
	ch := make(chan []byte, 1)
	go func() { n, _ := p.file.Read(out); ch <- append([]byte(nil), out[:n]...) }()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case b := <-ch:
			if len(b) > 0 {
				buf += string(b)
				if len(buf) >= max {
					if e := send(buf); e != nil {
						return e
					}
					buf = ""
				}
			}
			timer.Reset(time.Duration(batch) * time.Millisecond)
			go func() { n, _ := p.file.Read(out); ch <- append([]byte(nil), out[:n]...) }()
		case <-timer.C:
			if strings.TrimSpace(buf) != "" {
				if e := send(cleanANSI(buf)); e != nil {
					return e
				}
				buf = ""
			}
			return nil
		}
	}
}
