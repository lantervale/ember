//go:build darwin

package desktop //nolint:testpackage // white-box: drives IOKit's assertion without a driver

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// heldDisplay reports whether pmset lists, for this process, an assertion
// keeping the display awake for reason.
func heldDisplay(t *testing.T, reason string) bool {
	t.Helper()

	out, err := exec.Command("/usr/bin/pmset", "-g", "assertions").Output()
	if err != nil {
		t.Skipf("pmset: %v", err)
	}

	mine := fmt.Sprintf("pid %d(", os.Getpid())
	for line := range strings.SplitSeq(string(out), "\n") {
		if strings.Contains(line, mine) &&
			strings.Contains(line, "PreventUserIdleDisplaySleep") &&
			strings.Contains(line, reason) {
			return true
		}
	}

	return false
}

func TestTheDisplayIsHeldAndGivenBack(t *testing.T) {
	display := systemDisplay()
	reason := "ember test, keep awake"

	display.hold(reason)
	held := heldDisplay(t, reason)
	display.release()

	if !held {
		t.Fatal("pmset lists no assertion of this process keeping the display awake")
	}

	if heldDisplay(t, reason) {
		t.Fatal("given back, the assertion is gone")
	}
}
