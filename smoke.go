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
	return c.waitForWithin(want, 5*time.Second)
}

func (c *smokeCollector) waitForWithin(want string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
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
	collector := newSmokeCollector()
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
	long := `printf "%s-%s\n" long start; sleep 30`
	if runtime.GOOS == "windows" {
		long = `Write-Output ('long-' + 'start'); Start-Sleep -Seconds 30`
	}
	if e := p.Write(context.Background(), long+"\n", collector.send, 100, 8192); e != nil {
		return e
	}
	if e := collector.waitFor("long-start"); e != nil {
		return e
	}
	if e := p.Interrupt(); e != nil {
		return e
	}
	probe := `printf "%s-%s\n" interrupt ok`
	if runtime.GOOS == "windows" {
		probe = `Write-Output ('interrupt-' + 'ok')`
	}
	if e := smokeCommand(p, collector, probe); e != nil {
		return fmt.Errorf("Ctrl+C probe write failed: %w", e)
	}
	if e := collector.waitForWithin("interrupt-ok", 2*time.Second); e != nil {
		return fmt.Errorf("Ctrl+C acknowledgement missing: %w", e)
	}
	// A shell may terminate with the interrupted foreground process on some
	// POSIX job-control implementations. After the explicit acknowledgement,
	// verify that a fresh terminal can still execute commands.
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
