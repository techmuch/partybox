//go:build windows

package upgrade

import (
	"os"
	"os/exec"
)

// Reexec spawns the newly installed binary on Windows and exits cleanly.
func Reexec(exePath string, args []string) error {
	var cmdArgs []string
	if len(args) > 1 {
		cmdArgs = args[1:]
	}
	cmd := exec.Command(exePath, cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}
