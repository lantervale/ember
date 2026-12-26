//go:build chrome

package uichrome

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// displayRefused is in the first line a page prints when the X server
// refused it a connection: GLFW's init, in platform/desktop.
const displayRefused = "PlatformError: X11: Failed to open display"

// xSockets is where Linux lists every unix socket; the X server's are the
// ones named for its display, one for each client it holds and each
// socket it listens on.
const xSockets = "/proc/net/unix"

// displayRetryWait is how long a page refused its display waits before it
// is run again.
const displayRetryWait = time.Second

// refusedDisplay reports whether out, a page's output, opens with the
// display's refusal: that text alone, never a comparison's.
func refusedDisplay(out []byte) bool {
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")

	return strings.Contains(first, displayRefused)
}

// xClients counts the X server's sockets in table, /proc/net/unix's text.
func xClients(table io.Reader) int {
	count := 0
	lines := bufio.NewScanner(table)
	for lines.Scan() {
		if strings.Contains(lines.Text(), "/tmp/.X11-unix/X") {
			count++
		}
	}

	return count
}

// xClientsNow is xClients on this machine, -1 where there is no table.
func xClientsNow() int {
	f, err := os.Open(xSockets)
	if err != nil {
		return -1
	}
	defer f.Close()

	return xClients(f)
}

// onceMore is a page's output, run by attempt. A page the X server refused
// its display is run once more a second later (#1342), and the retry is
// recorded for the parity table as a "retry" row, so a run that needed one
// is counted and not only logged. The row's note holds the reading: the
// server's sockets at the refusal and at the second run, and what that run
// did; the shard runner keeps no log of a test that passed, so the note is
// where the reading survives when the retry drew. Any other failure is the
// first run's.
func onceMore(t testing.TB, name string, attempt func() ([]byte, error)) ([]byte, error) {
	t.Helper()
	out, err := attempt()
	if err == nil || !refusedDisplay(out) {
		return out, err
	}

	refused := xClientsNow()
	time.Sleep(displayRetryWait)
	out, err = attempt()
	again := xClientsNow()

	note := fmt.Sprintf("%d X sockets at the refusal, %d a second later, then %s", refused, again, secondRun(out, err))
	t.Logf("%s: the X server refused the page its display; %s", name, note)
	record(t, Result{Kind: "retry", Name: name, OK: err == nil, Note: note})

	return out, err
}

// secondRun says what a page's second run did: drew, was refused again, or
// failed another way.
func secondRun(out []byte, err error) string {
	switch {
	case err == nil:
		return "drew"
	case refusedDisplay(out):
		return "refused again"
	default:
		return "failed otherwise"
	}
}
