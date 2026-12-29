//go:build !windows

package upgrade

import (
	"os"
	"syscall"
)

// Reexec replaces the current server process in-place with the newly installed
// binary on macOS and Linux (preserving PID and systemd/launchd supervision).
func Reexec(exePath string, args []string) error {
	return syscall.Exec(exePath, args, os.Environ())
}
