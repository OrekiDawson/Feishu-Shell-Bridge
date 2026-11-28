//go:build windows

package main

import (
	"context"
	"errors"
)

type PTY struct{}

func StartPTY(Config) (PTY, error) {
	return PTY{}, errors.New("Windows ConPTY adapter is reserved for the Windows build")
}
func (PTY) Close()           {}
func (PTY) PID() int         { return 0 }
func (PTY) Shell() string    { return "pwsh" }
func (PTY) CWD() string      { return "" }
func (PTY) Interrupt() error { return nil }
func (PTY) EOF() error       { return nil }
func (PTY) Write(context.Context, string, func(string) error, int, int) error {
	return errors.New("not implemented")
}
