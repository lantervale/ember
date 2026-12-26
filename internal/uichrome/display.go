//go:build chrome

package uichrome

import (
	"bufio"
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
// its display is run once more a second later (#1342): the refusal, the
// server's sockets at each try and the second outcome are logged, and the
// retry is recorded for the parity table as a "retry", so a run that
// needed one is counted and not only logged. Any other failure is the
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

	outcome := "drew"
	if err != nil {
		outcome = "refused again"
	}
	t.Logf(
		"%s: the X server refused the page its display, %d X sockets open; run again a second later: %s, %d open",
		name, refused, outcome, again,
	)
	record(t, Result{Kind: "retry", Name: name, OK: err == nil})

	return out, err
}
