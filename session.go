package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Session struct {
	cfg       Config
	pty       PTY
	mu        sync.Mutex
	commandMu sync.Mutex
	seen      map[string]time.Time
}

func NewSession(c Config) (*Session, error) {
	p, e := StartPTY(c)
	if e != nil {
		return nil, e
	}
	return &Session{cfg: c, pty: p, seen: map[string]time.Time{}}, nil
}
func (s *Session) Close() { s.pty.Close() }
func (s *Session) Seen(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, t := range s.seen {
		if now.Sub(t) > s.cfg.DedupeTTL {
			delete(s.seen, k)
		}
	}
	if _, ok := s.seen[id]; ok {
		return true
	}
	s.seen[id] = now
	return false
}
func (s *Session) Handle(ctx context.Context, input string, send func(string) error) error {
	if strings.TrimSpace(input) == "/stop" {
		s.mu.Lock()
		p := s.pty
		s.mu.Unlock()
		return p.Interrupt()
	}
	s.commandMu.Lock()
	defer s.commandMu.Unlock()
	switch strings.TrimSpace(input) {
	case "/help":
		return send("/help /new /stop /status /reset /eof\n普通消息直接发送给当前 Shell。")
	case "/new":
		s.mu.Lock()
		s.pty.Close()
		p, e := StartPTY(s.cfg)
		if e == nil {
			s.pty = p
		}
		s.mu.Unlock()
		if e != nil {
			return e
		}
		return send("terminal session created")
	case "/status":
		return send(fmt.Sprintf("pid=%d shell=%s cwd=%s", s.pty.PID(), s.pty.Shell(), s.pty.CWD()))
	case "/reset":
		s.mu.Lock()
		s.pty.Close()
		p, e := StartPTY(s.cfg)
		if e == nil {
			s.pty = p
		}
		s.mu.Unlock()
		if e != nil {
			return e
		}
		return send("terminal session reset")
	case "/eof":
		return s.pty.EOF()
	}
	return s.pty.Write(ctx, input+"\n", send, s.cfg.OutputBatchMS, s.cfg.MaxMessageBytes)
}
