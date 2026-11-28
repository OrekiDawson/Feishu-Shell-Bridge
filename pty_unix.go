//go:build !windows

package main

import (
	"context"
	"github.com/creack/pty"
	"os"
	"os/exec"
	"strconv"
)

type PTY struct {
	cmd        *exec.Cmd
	file       *os.File
	stream     *ptyStream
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
	if e != nil {
		return PTY{}, e
	}
	return PTY{cmd: cmd, file: f, stream: newPTYStream(f.Read), shell: shell, cwd: cwd}, nil
}
func (p PTY) Close() {
	if p.stream != nil {
		p.stream.close()
	}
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
func (p PTY) CWD() string {
	if p.cmd != nil && p.cmd.Process != nil {
		if cwd, err := os.Readlink("/proc/" + strconv.Itoa(p.cmd.Process.Pid) + "/cwd"); err == nil {
			return cwd
		}
	}
	return p.cwd
}
func (p PTY) Interrupt() error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Signal(os.Interrupt)
}
func (p PTY) EOF() error { _, e := p.file.Write([]byte{4}); return e }
func (p PTY) Write(ctx context.Context, input string, send func(string) error, batch, max int) error {
	if p.stream == nil {
		return os.ErrInvalid
	}
	p.stream.setMax(max)
	return p.stream.write(ctx, p.file.Write, input, send, durationMS(batch))
}
