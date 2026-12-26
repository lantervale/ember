//go:build chrome

package chrome

import (
	"context"
	"os/exec"
	"time"
)

// helpersWait is how long Chrome's helper processes may keep its standard
// error open once the browser has been killed: Close waits for them that
// long, then closes the pipe under them, in place of waiting for as long
// as the last of them lives.
const helpersWait = time.Second

// command is the browser's process, exe with args: what it prints on its
// standard error is kept in b.said (and whole in a file when
// EMBER_CHROME_STDERR_DIR names a folder), through a pipe a helper that
// outlives the browser holds for helpersWait at most.
func (b *Browser) command(exe string, args ...string) *exec.Cmd {
	//nolint:gosec // the browser the developer names in EMBER_CHROME, with the harness's own flags
	cmd := exec.CommandContext(context.Background(), exe, args...)
	cmd.Stderr = b.stderrSink()
	cmd.WaitDelay = helpersWait

	return cmd
}
