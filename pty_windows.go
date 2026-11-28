//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	gopty "github.com/aymanbagabas/go-pty"
)

type PTY struct {
	terminal   gopty.Pty
	cmd        *gopty.Cmd
	stream     *ptyStream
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
	var err error
	// Use one absolute path for both CreateProcess's current directory and
	// pwsh's -WorkingDirectory. Passing a relative path to both would resolve
	// it twice when the parent process changes directory for CreateProcess.
	cwd, err = filepath.Abs(cwd)
	if err != nil {
		return PTY{}, fmt.Errorf("resolve working directory: %w", err)
	}
	terminal, err := gopty.New()
	if err != nil {
		return PTY{}, fmt.Errorf("create ConPTY: %w", err)
	}
	args := []string{shell}
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(shell)), ".exe")
	if strings.HasSuffix(base, "pwsh") {
		args = append(args, "-NoLogo", "-NoProfile", "-WorkingDirectory", cwd)
	} else if strings.HasSuffix(base, "powershell") {
		// Windows PowerShell 5.1 does not support -WorkingDirectory. The
		// go-pty Cmd.Dir path is passed to CreateProcess as its current dir.
		args = append(args, "-NoLogo", "-NoProfile")
	}
	cmd := terminal.Command(shell, args[1:]...)
	cmd.Dir = cwd
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		_ = terminal.Close()
		return PTY{}, fmt.Errorf("start ConPTY shell: %w", err)
	}
	stream := newPTYStream(terminal.Read)
	return PTY{terminal: terminal, cmd: cmd, stream: stream, shell: shell, cwd: cwd}, nil
}

func (p PTY) Close() {
	if p.stream != nil {
		p.stream.close()
	}
	if p.terminal != nil {
		_ = p.terminal.Close()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
		// ConPTY shutdown has already detached the child. Release the Windows
		// process handle instead of calling Wait after the pseudo console is
		// closed; go-pty's x64 runner can otherwise hit STATUS_HEAP_CORRUPTION.
		_ = p.cmd.Process.Release()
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
	if p.terminal == nil {
		return nil
	}
	_, err := p.terminal.Write([]byte{3})
	return err
}
func (p PTY) EOF() error {
	if p.terminal == nil {
		return nil
	}
	_, err := p.terminal.Write([]byte{4})
	return err
}
func (p PTY) Write(ctx context.Context, input string, send func(string) error, batch, max int) error {
	if p.terminal == nil || p.stream == nil {
		return errors.New("ConPTY is not running")
	}
	p.stream.setMax(max)
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\n", "\r\n")
	return p.stream.write(ctx, p.terminal.Write, input, send, durationMS(batch))
}
