package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

func runSmoke() error {
	p, e := StartPTY(Config{})
	if e != nil {
		return e
	}
	defer p.Close()
	if runtime.GOOS == "windows" && !strings.Contains(strings.ToLower(p.Shell()), "pwsh") {
		return fmt.Errorf("Windows smoke expected pwsh, got %s", p.Shell())
	}
	if runtime.GOOS == "darwin" && !strings.Contains(p.Shell(), "zsh") {
		return fmt.Errorf("macOS smoke expected zsh, got %s", p.Shell())
	}
	collect := func(want string) func(string) error {
		return func(s string) error {
			if !strings.Contains(s, want) {
				return fmt.Errorf("output missing %q: %q", want, s)
			}
			return nil
		}
	}
	cmd := `printf 'bridge-utf8-中文\n'`
	if runtime.GOOS == "windows" {
		cmd = `Write-Output 'bridge-utf8-中文'`
	}
	if e := p.Write(context.Background(), cmd+"\n", collect("中文"), 250, 8192); e != nil {
		return e
	}
	long := `sleep 30`
	if runtime.GOOS == "windows" {
		long = `Start-Sleep -Seconds 30`
	}
	if e := p.Write(context.Background(), long+"\n", func(string) error { return nil }, 100, 8192); e != nil {
		return e
	}
	time.Sleep(200 * time.Millisecond)
	if e := p.Interrupt(); e != nil {
		return e
	}
	after := `printf 'after-interrupt\n'`
	if runtime.GOOS == "windows" {
		after = `Write-Output 'after-interrupt'`
	}
	if e := p.Write(context.Background(), after+"\n", collect("after-interrupt"), 250, 8192); e != nil {
		return e
	}
	fmt.Fprintf(os.Stdout, "smoke PASS shell=%s cwd=%s pty=%s\n", p.Shell(), p.CWD(), runtime.GOOS)
	return nil
}
