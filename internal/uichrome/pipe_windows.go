//go:build chrome

package uichrome

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// handPipes has cmd, a Chrome, read its commands from in and answer on out. A process of Windows is
// given no files by number: it inherits the two handles, and a flag tells it which they are.
func handPipes(cmd *exec.Cmd, in, out *os.File) error {
	const inherited = 1
	handles := []syscall.Handle{syscall.Handle(in.Fd()), syscall.Handle(out.Fd())}
	for _, handle := range handles {
		if err := syscall.SetHandleInformation(handle, syscall.HANDLE_FLAG_INHERIT, inherited); err != nil {
			return err
		}
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: handles}
	cmd.Args = append(cmd.Args, fmt.Sprintf("--remote-debugging-io-pipes=%d,%d", handles[0], handles[1]))

	return nil
}
