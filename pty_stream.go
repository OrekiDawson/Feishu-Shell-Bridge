package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

func durationMS(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// ptyStream owns the only read pipeline for a terminal. Platform adapters only
// provide the raw read/write functions; they must never start another reader.
type ptyStream struct {
	chunks     chan []byte
	activityCh chan struct{}
	ready      chan struct{}
	sendQueue  chan outputMessage
	done       chan struct{}

	handlerMu sync.RWMutex
	handler   func(string) error

	errMu      sync.Mutex
	err        error
	maxMu      sync.RWMutex
	max        int
	overflowMu sync.Mutex
	overflow   []outputMessage

	closeOnce sync.Once
}

type outputMessage struct {
	handler func(string) error
	text    string
	max     int
}

func newPTYStream(read func([]byte) (int, error)) *ptyStream {
	s := &ptyStream{chunks: make(chan []byte, 32), activityCh: make(chan struct{}, 1), ready: make(chan struct{}), sendQueue: make(chan outputMessage, 64), done: make(chan struct{})}
	var readyOnce sync.Once
	go func() {
		defer close(s.chunks)
		buf := make([]byte, 8192)
		for {
			n, err := read(buf)
			if n > 0 {
				readyOnce.Do(func() { close(s.ready) })
				select {
				case s.activityCh <- struct{}{}:
				default:
				}
				part := append([]byte(nil), buf[:n]...)
				select {
				case s.chunks <- part:
				case <-s.done:
					return
				}
			}
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					s.errMu.Lock()
					s.err = err
					s.errMu.Unlock()
				}
				return
			}
		}
	}()
	go s.dispatch()
	go s.sendLoop()
	return s
}

func (s *ptyStream) waitReady(ctx context.Context) error {
	select {
	case <-s.ready:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *ptyStream) sendLoop() {
	for {
		var msg outputMessage
		select {
		case msg = <-s.sendQueue:
		case <-s.done:
			return
		}
		if err := sendChunks(msg.handler, msg.text, msg.max); err != nil {
			s.setError(err)
		}
		s.overflowMu.Lock()
		overflow := s.overflow
		s.overflow = nil
		s.overflowMu.Unlock()
		for _, extra := range overflow {
			if err := sendChunks(extra.handler, extra.text, extra.max); err != nil {
				s.setError(err)
			}
		}
	}
}

func (s *ptyStream) dispatch() {
	var pending strings.Builder
	cleaner := newANSIStreamCleaner()
	var timer *time.Timer
	var timerC <-chan time.Time
	flush := func() {
		if pending.Len() == 0 {
			return
		}
		text := cleaner.Flush(pending.String())
		pending.Reset()
		if text == "" {
			return
		}
		s.handlerMu.RLock()
		h := s.handler
		s.handlerMu.RUnlock()
		if h != nil {
			s.maxMu.RLock()
			max := s.max
			s.maxMu.RUnlock()
			if max <= 0 {
				max = 2800
			}
			msg := outputMessage{handler: h, text: text, max: max}
			select {
			case s.sendQueue <- msg:
			default:
				s.overflowMu.Lock()
				s.overflow = append(s.overflow, msg)
				s.overflowMu.Unlock()
			}
		}
	}
	for {
		select {
		case chunk, ok := <-s.chunks:
			if !ok {
				if timer != nil {
					timer.Stop()
				}
				flush()
				return
			}
			pending.WriteString(cleaner.Filter(string(chunk)))
			if timer == nil {
				timer = time.NewTimer(120 * time.Millisecond)
				timerC = timer.C
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(120 * time.Millisecond)
				timerC = timer.C
			}
		case <-timerC:
			flush()
			timerC = nil
		}
	}
}

func (s *ptyStream) setHandler(h func(string) error) {
	s.handlerMu.Lock()
	s.handler = h
	s.handlerMu.Unlock()
}

func (s *ptyStream) close() { s.closeOnce.Do(func() { close(s.done) }) }

func (s *ptyStream) write(ctx context.Context, write func([]byte) (int, error), input string, send func(string) error, batch time.Duration) error {
	s.setHandler(send)
	for {
		select {
		case <-s.activityCh:
		default:
			goto drained
		}
	}
drained:
	if _, err := write([]byte(input)); err != nil {
		return err
	}
	// Return after a quiet period, while the handler remains installed so that
	// output from long-running/background jobs continues to be forwarded.
	timer := time.NewTimer(batch)
	defer timer.Stop()
	seenOutput := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			if !seenOutput {
				return nil
			}
			if err := s.lastError(); err != nil {
				return err
			}
			return nil
		case <-s.activityCh:
			seenOutput = true
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(batch)
		}
	}
}

func (s *ptyStream) setMax(max int) {
	s.maxMu.Lock()
	s.max = max
	s.maxMu.Unlock()
}

func (s *ptyStream) lastError() error {
	s.errMu.Lock()
	defer s.errMu.Unlock()
	err := s.err
	s.err = nil
	return err
}

func (s *ptyStream) setError(err error) { s.errMu.Lock(); s.err = err; s.errMu.Unlock() }

func sendChunks(send func(string) error, text string, max int) error {
	for _, part := range chunk(text, max) {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if err := send(part); err != nil {
			return err
		}
	}
	return nil
}
