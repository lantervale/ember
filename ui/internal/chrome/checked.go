//go:build chrome

package chrome

import (
	"fmt"
	"os"
	"sync"
)

// otherEnv, set to 1, has the tests run on a Chrome that is not the pinned one, on
// purpose: to see what a new version changes, or where Chrome for Testing has no
// build.
const otherEnv = "EMBER_CHROME_OTHER"

//nolint:gochecknoglobals // the browsers this process has checked
var checked struct {
	sync.Mutex
	paths map[string]bool
}

// checkedBrowser is browser, its version told once. One that is not the pinned
// build ends the process there, before a test passes or fails on it: its results
// would be taken for the pinned one's.
func checkedBrowser() string {
	exe := browser()
	checked.Lock()
	defer checked.Unlock()
	if checked.paths[exe] {
		return exe
	}

	line, refused := verdict(exe, os.Getenv(otherEnv) == "1")
	fmt.Fprintln(os.Stderr, line)
	if refused {
		os.Exit(1)
	}

	if checked.paths == nil {
		checked.paths = map[string]bool{}
	}
	checked.paths[exe] = true

	return exe
}

// verdict is what to say of the Chrome at exe, and whether it is refused, other
// being whether one that is not the pinned build may run.
func verdict(exe string, other bool) (string, bool) {
	name, isPinned, err := told(exe)
	switch {
	case err != nil:
		return fmt.Sprintf("%v: task chrome fetches %s", err, pinnedName()), true
	case isPinned:
		return "chrome: " + name, false
	case other:
		return fmt.Sprintf("chrome: %s, not the pinned %s, as %s asks", name, pinnedName(), otherEnv), false
	}

	return fmt.Sprintf("chrome: %s is %s, not the pinned %s: run task chrome, or set %s=1 to use it on purpose",
		exe, name, pinnedName(), otherEnv), true
}
