//go:build !windows

package procutil

import (
	"errors"
	"syscall"
)

// Alive melaporkan apakah proses dengan PID itu masih ada.
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
