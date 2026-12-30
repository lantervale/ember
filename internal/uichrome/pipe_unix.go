//go:build chrome && !windows

package uichrome

import (
	"os"
	"os/exec"
)

// handPipes has cmd, a Chrome, read its commands from in and answer on out: its files 3 and 4.
func handPipes(cmd *exec.Cmd, in, out *os.File) error {
	cmd.ExtraFiles = []*os.File{in, out}

	return nil
}
