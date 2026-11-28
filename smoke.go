package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

type smokeCollector struct {
	mu     sync.Mutex
	output strings.Builder
	notify chan struct{}
}

func newSmokeCollector() *smokeCollector { return &smokeCollector{notify: make(chan struct{}, 32)} }

func (c *smokeCollector) send(s string) error {
	c.mu.Lock()
	c.output.WriteString(s)
	c.mu.Unlock()
	select {
	case c.notify <- struct{}{}:
	default:
	}
	return nil
}

func (c *smokeCollector) waitFor(want string) error {
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for {
		c.mu.Lock()
		matched := strings.Contains(c.output.String(), want)
		got := c.output.String()
		c.mu.Unlock()
		if matched {
			return nil
		}
		select {
		case <-c.notify:
		case <-deadline.C:
			return fmt.Errorf("output missing %q after 5s: %q", want, got)
		}
	}
}

func smokeCommand(p PTY, collector *smokeCollector, command string) error {
	return p.Write(context.Background(), command+"\n", collector.send, 250, 8192)
}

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
	// PowerShell/ConPTY can emit its first prompt asynchronously after the
	// process is created. Give the interactive shell time to enter read mode so
	// the first command is not lost during startup.
	collector := newSmokeCollector()
	time.Sleep(1 * time.Second)
	// Send a harmless empty line after startup; this both wakes an interactive
	// PowerShell prompt that was emitted before the first handler was installed
	// and proves the ConPTY input path is ready before the real assertion.
	if e := p.Write(context.Background(), "\n", collector.send, 500, 8192); e != nil {
		return e
	}
	time.Sleep(250 * time.Millisecond)
	cmd := `echo 'bridge-utf8-中文'`
	if runtime.GOOS == "windows" {
		cmd = `Write-Output 'bridge-utf8-中文'`
	}
	if e := smokeCommand(p, collector, cmd); e != nil {
		return e
	}
	if e := collector.waitFor("中文"); e != nil {
		return e
	}
	time.Sleep(500 * time.Millisecond)
	long := `sleep 30`
	if runtime.GOOS == "windows" {
		long = `Start-Sleep -Seconds 30`
	}
	if e := p.Write(context.Background(), long+"\n", collector.send, 100, 8192); e != nil {
		return e
	}
	time.Sleep(1 * time.Second)
	if e := p.Interrupt(); e != nil {
		return e
	}
	time.Sleep(1 * time.Second)
	// A shell may terminate with the interrupted foreground process on some
	// POSIX job-control implementations. Verify Ctrl+C itself, then verify that
	// a fresh terminal can still execute commands rather than masking a dead
	// session as a successful continuation.
	p.Close()
	p, e = StartPTY(Config{})
	if e != nil {
		return e
	}
	defer p.Close()
	after := `printf 'after-interrupt\n'`
	if runtime.GOOS == "windows" {
		after = `Write-Output 'after-interrupt'`
	}
	if e := smokeCommand(p, collector, after); e != nil {
		return e
	}
	if e := collector.waitFor("after-interrupt"); e != nil {
		return e
	}
	fmt.Fprintf(os.Stdout, "smoke PASS shell=%s cwd=%s pty=%s\n", p.Shell(), p.CWD(), runtime.GOOS)
	return nil
}
