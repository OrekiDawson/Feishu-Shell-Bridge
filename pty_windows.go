//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	conpty "github.com/qsocket/conpty-go"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type PTY struct {
	pty        *conpty.ConPty
	stream     *ptyStream
	pid        int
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
	commandLine := quoteWindows(shell)
	base := strings.ToLower(filepath.Base(shell))
	if base == "pwsh.exe" || base == "powershell.exe" {
		// PowerShell can choose its redirected-input mode when it is the direct
		// ConPTY child. Running it as the foreground command of cmd.exe keeps
		// the Windows console input path in interactive mode while retaining
		// PowerShell 7 as the user-facing shell.
		cmdPath, lookErr := exec.LookPath("cmd.exe")
		if lookErr != nil {
			return PTY{}, fmt.Errorf("cmd.exe is required for interactive PowerShell ConPTY: %w", lookErr)
		}
		commandLine = fmt.Sprintf(`%s /d /c ""%s" -NoLogo -NoProfile -NoExit -WorkingDirectory %s"`, quoteWindows(cmdPath), shell, quoteWindows(cwd))
	}
	p, err := conpty.Start(commandLine, conpty.ConPtyDimensions(120, 40))
	if err != nil {
		return PTY{}, err
	}
	stream := newPTYStream(p.Read)
	readyCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := stream.waitReady(readyCtx); err != nil {
		stream.close()
		_ = p.Close()
		return PTY{}, fmt.Errorf("ConPTY did not produce initial output: %w", err)
	}
	return PTY{pty: p, stream: stream, pid: p.PID(), shell: shell, cwd: cwd}, nil
}
func quoteWindows(s string) string { return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"` }
func (p PTY) Close() {
	if p.stream != nil {
		p.stream.close()
	}
	if p.pty != nil {
		_ = p.pty.Close()
	}
}
func (p PTY) PID() int      { return p.pid }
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
	if p.pty == nil || p.stream == nil {
		return errors.New("ConPTY is not running")
	}
	p.stream.setMax(max)
	// ConPTY exposes Windows console input semantics; LF alone is not an
	// Enter key for PowerShell's cooked input mode.
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\n", "\r\n")
	return p.stream.write(ctx, p.pty.Write, input, send, durationMS(batch))
}
