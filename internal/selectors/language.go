package selectors

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// Language is e's language: what e says, or the nearest element above it
// that says one (dom.LangAttr), else the Document's.
func Language(e *dom.Node) string {
	for p := e; ; p = dom.ParentOf(p) {
		if v, ok := dom.LangAttr(p); ok {
			return v
		}
		if dom.ParentOf(p) == nil {
			return dom.Data(p).Language()
		}
	}
}

// langMatches reports whether the language tag is in the range :lang()
// was given, as Chrome has it: the range or it followed by a hyphen,
// whatever the case, both well formed, and a wildcard matching nothing.
func langMatches(tag, rng string) bool {
	if !wellFormed(tag) || !wellFormed(rng) || len(tag) < len(rng) || !strings.EqualFold(tag[:len(rng)], rng) {
		return false
	}
	return len(tag) == len(rng) || tag[len(rng)] == '-'
}

// wellFormed reports whether s is subtags of ASCII letters and digits
// joined by hyphens, the first of letters alone.
func wellFormed(s string) bool {
	for i, sub := range strings.Split(s, "-") {
		if sub == "" {
			return false
		}
		for _, r := range sub {
			letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			if !letter && (i == 0 || r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}
