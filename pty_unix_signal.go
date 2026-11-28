//go:build !windows

package main

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func interruptForeground(file *os.File, fallbackPID int) error {
	pgid, err := unix.IoctlGetInt(int(file.Fd()), unix.TIOCGPGRP)
	if err == nil && pgid > 0 {
		return syscall.Kill(-pgid, syscall.SIGINT)
	}
	return syscall.Kill(-fallbackPID, syscall.SIGINT)
}
