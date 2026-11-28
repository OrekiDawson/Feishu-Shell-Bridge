//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	conpty "github.com/qsocket/conpty-go"
	"io"
	"os/exec"
	"strings"
	"time"
)

type PTY struct {
	pty        *conpty.ConPty
	shell, cwd string
}

func StartPTY(c Config) (PTY, error) {
	shell := c.Shell
	if shell == "" {
		var err error
		shell, err = exec.LookPath("pwsh")
		if err != nil {
			return PTY{}, errors.New("PowerShell 7 (pwsh) is required on Windows; set shell explicitly to override")
		}
	}
	cwd := c.WorkingDir
	if cwd == "" {
		cwd = "."
	}
	p, err := conpty.Start(fmt.Sprintf(`%s -NoLogo -NoProfile -WorkingDirectory %s`, quoteWindows(shell), quoteWindows(cwd)), conpty.ConPtyDimensions(120, 40))
	if err != nil {
		return PTY{}, err
	}
	return PTY{pty: p, shell: shell, cwd: cwd}, nil
}
func quoteWindows(s string) string { return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"` }
func (p PTY) Close() {
	if p.pty != nil {
		_ = p.pty.Close()
	}
}
func (p PTY) PID() int      { return 0 }
func (p PTY) Shell() string { return p.shell }
func (p PTY) CWD() string   { return p.cwd }
func (p PTY) Interrupt() error {
	if p.pty == nil {
		return nil
	}
	_, e := p.pty.Write([]byte{3})
	return e
}
func (p PTY) EOF() error {
	if p.pty == nil {
		return nil
	}
	_, e := p.pty.Write([]byte{4})
	return e
}
func (p PTY) Write(ctx context.Context, input string, send func(string) error, batch, max int) error {
	if p.pty == nil {
		return errors.New("ConPTY is not running")
	}
	if _, e := p.pty.Write([]byte(input)); e != nil {
		return e
	}
	buf := ""
	timer := time.NewTimer(time.Duration(batch) * time.Millisecond)
	defer timer.Stop()
	ch := make(chan []byte, 1)
	read := func() {
		b := make([]byte, 4096)
		n, e := p.pty.Read(b)
		if e == nil || e == io.EOF {
			ch <- append([]byte(nil), b[:n]...)
		} else {
			ch <- nil
		}
	}
	go read()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case b := <-ch:
			if len(b) > 0 {
				buf += string(b)
				if len(buf) >= max {
					if e := send(cleanANSI(buf)); e != nil {
						return e
					}
					buf = ""
				}
			}
			timer.Reset(time.Duration(batch) * time.Millisecond)
			go read()
		case <-timer.C:
			if strings.TrimSpace(buf) != "" {
				if e := send(cleanANSI(buf)); e != nil {
					return e
				}
			}
			return nil
		}
	}
}
