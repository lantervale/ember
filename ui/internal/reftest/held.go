package reftest

import (
	"fmt"
	"slices"
	"strings"
)

// Held is what a run of the gate is held to.
type Held struct {
	// Listed are the tests of the gate's list.
	Listed map[string]Expectation
	// Failing are those known to fail in the faces the run draws in.
	Failing map[string]Expectation
	// Dirs are the folders it draws the tests of: it says nothing of the others.
	Dirs []string
}

// Broken says what is not as h has it in results, a line for each test: one that fails, one known to fail that
// passes or breaks another way, as by a panic, and one that was not drawn.
func (h Held) Broken(results []Result) []string {
	var broken []string
	drawn := map[string]bool{}
	for _, r := range results {
		drawn[r.Path] = true
		if !h.Listed[r.Path].Ref {
			continue
		}

		known := h.Failing[r.Path].Ref
		switch {
		case r.Status == Pass && known:
			broken = append(broken, r.Path+": passes now, and is listed as failing in these faces")
		case r.Status == Pass, r.Status == Fail && known:
		default:
			broken = append(broken, fmt.Sprintf("%s: %s: %s", r.Path, r.Status, r.Reason))
		}
	}

	for path, e := range h.Listed {
		if e.Ref && !drawn[path] && h.draws(path) {
			broken = append(broken, path+": not in the checkout's manifest")
		}
	}
	slices.Sort(broken)

	return broken
}

func (h Held) draws(path string) bool {
	return slices.ContainsFunc(h.Dirs, func(dir string) bool {
		folder := strings.TrimSuffix(dir, "/") + "/"

		return strings.HasPrefix(path, folder)
	})
}
