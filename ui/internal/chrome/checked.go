//go:build chrome

package chrome

import (
	"fmt"
	"os"
	"regexp"
	"sync"
)

// otherEnv, set to the major version of a Chrome that is not the pinned one, has
// the tests run on it on purpose: to see what a new version changes, or where Chrome
// for Testing has no build. It names the version, so that one left set lets no later
// Chrome through.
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
	if refused := checkOnce(exe); refused {
		os.Exit(1)
	}

	return exe
}

// checkOnce says what the Chrome at exe is, the first time it is asked, and reports
// whether it is refused.
func checkOnce(exe string) bool {
	checked.Lock()
	defer checked.Unlock()
	if checked.paths[exe] {
		return false
	}

	line, refused := verdict(exe, os.Getenv(otherEnv))
	fmt.Fprintln(os.Stderr, line)
	if refused {
		return true
	}

	if checked.paths == nil {
		checked.paths = map[string]bool{}
	}
	checked.paths[exe] = true

	return false
}

// verdict is what to say of the Chrome at exe, and whether it is refused, other
// being the major version that may run beside the pinned build.
func verdict(exe, other string) (string, bool) {
	name, isPinned, err := told(exe)
	switch {
	case err != nil:
		return fmt.Sprintf("%v: task chrome fetches %s", err, pinnedName()), true
	case isPinned:
		return "chrome: " + name, false
	case other != "" && other == majorSaid(name):
		return fmt.Sprintf("chrome: %s, not the pinned %s, as %s asks", name, pinnedName(), otherEnv), false
	}

	return fmt.Sprintf("chrome: %s is %s, not the pinned %s: run task chrome, or set %s=%s to use it on purpose",
		exe, name, pinnedName(), otherEnv, majorSaid(name)), true
}

var versionSaid = regexp.MustCompile(`(\d+)(\.\d+){3}`)

// majorSaid is the major version in what a Chrome says of itself, "" for none.
func majorSaid(name string) string {
	found := versionSaid.FindStringSubmatch(name)
	if found == nil {
		return ""
	}

	return found[1]
}
