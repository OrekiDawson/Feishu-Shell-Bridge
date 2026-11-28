//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// conpty-go starts the child internally but does not expose ProcessInformation.
// Locate the just-created direct child without weakening the process boundary.
func findConPTYChildPID(shell string) int {
	want := strings.ToLower(filepath.Base(shell))
	parent := uint32(os.Getpid())
	for attempt := 0; attempt < 20; attempt++ {
		snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
		if err == nil {
			entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
			if windows.Process32First(snapshot, &entry) == nil {
				for {
					name := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
					if entry.ParentProcessID == parent && (name == want || name == "pwsh.exe" || name == "powershell.exe") {
						_ = windows.CloseHandle(snapshot)
						return int(entry.ProcessID)
					}
					if windows.Process32Next(snapshot, &entry) != nil {
						break
					}
				}
			}
			_ = windows.CloseHandle(snapshot)
		}
		time.Sleep(10 * time.Millisecond)
	}
	return 0
}
