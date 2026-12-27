package cascade

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// traceUnder is the fewest elements a cause restyles to be told of.
const traceUnder = 50

// restyleTrace is a measure-only record of why a partial restyle reached
// what it did (ember#1625, ember#1635). Not for main.
type restyleTrace struct {
	own    map[string]int
	causes []tracedCause
	// readers are the selectors reading a key that spread, once a key.
	readers []string
}

type tracedCause struct {
	text  string
	under int
}

// ownRestyle counts an element restyled for itself, by what changed on it.
func (t *restyleTrace) ownRestyle(data *dom.Pipeline, named, reached bool) {
	why := "asked"
	switch {
	case data.Style == nil:
		why = "new"
	case len(data.Changed) > 0:
		why = "changed " + tracedKeys(data.Changed)
	case named:
		why = "named from above"
	case reached:
		why = "state from above"
	}
	if t.own == nil {
		t.own = map[string]int{}
	}
	t.own[why]++
}

// cause notes that what is said of an element restyled under others.
func (t *restyleTrace) cause(text string, under int) {
	if under >= traceUnder {
		t.causes = append(t.causes, tracedCause{text, under})
	}
}

// lines are the trace of a pass, its widest causes first.
func (t *restyleTrace) lines() []string {
	var own []tracedCause
	for why, count := range t.own {
		own = append(own, tracedCause{"own: " + why, count})
	}
	widestFirst := func(a, b tracedCause) int {
		return cmp.Or(cmp.Compare(b.under, a.under), cmp.Compare(a.text, b.text))
	}
	slices.SortFunc(own, widestFirst)
	slices.SortStableFunc(t.causes, widestFirst)

	var out []string
	for _, c := range own[:min(len(own), 8)] {
		out = append(out, fmt.Sprintf("part %s: %d", c.text, c.under))
	}
	for _, c := range t.causes[:min(len(t.causes), 16)] {
		out = append(out, fmt.Sprintf("part %s: %d under", c.text, c.under))
	}

	return out
}

// tracedElement is n and its parent, as a selector would name them.
func tracedElement(n *dom.Node) string {
	if p := n.Parent(); p != nil {
		return tracedName(p) + " > " + tracedName(n)
	}
	return tracedName(n)
}

func tracedName(n *dom.Node) string {
	name := n.TagName()
	if n.ID() != "" {
		name += "#" + n.ID()
	}
	for _, c := range n.Classes()[:min(len(n.Classes()), 3)] {
		name += "." + c
	}
	return name
}

func tracedKeys(changed []string) string {
	keys := slices.Clone(changed)
	slices.Sort(keys)
	more := ""
	if len(keys) > 6 {
		more = fmt.Sprintf(" and %d more", len(keys)-6)
		keys = keys[:6]
	}
	return "[" + strings.Join(keys, " ") + more + "]"
}

//nolint:gochecknoglobals // measure only
var tracedReaders = map[string]bool{}

// traceReaders lists, once a key, the selectors reading it above their
// subject, with how many elements of the tree each subject can be.
func (r *restyler) traceReaders(changed []string) {
	for _, k := range changed {
		if tracedReaders[k] {
			continue
		}
		tracedReaders[k] = true

		var found []tracedCause
		for _, s := range r.sheets {
			for _, rule := range s.Rules {
				for _, sel := range rule.Selectors() {
					if !readsAbove(sel, k) {
						continue
					}
					one := &subjects{}
					one.add(selectors.SubjectCompound(sel), nil)
					found = append(found, tracedCause{sel.String(), r.countHeld(one)})
				}
			}
		}
		slices.SortStableFunc(found, func(a, b tracedCause) int { return cmp.Compare(b.under, a.under) })
		r.trace.readers = append(r.trace.readers, fmt.Sprintf("part %s is read above by %d selectors", k, len(found)))
		for _, c := range found[:min(len(found), 30)] {
			r.trace.readers = append(r.trace.readers, fmt.Sprintf("part %s read by (%d elements) %.200s", k, c.under, c.text))
		}
	}
}

func readsAbove(sel selectors.Selector, k string) bool {
	reads := false
	if k == ":has" {
		selectors.HasReads(sel, func(_ []*selectors.Compound, _ []selectors.Selector, away, beside bool) {
			reads = reads || away && !beside
		})
		return reads
	}
	selectors.AboveKeys(sel, func(key string) { reads = reads || key == k })
	return reads
}

func (r *restyler) countHeld(s *subjects) int {
	count := 0
	r.env.root.Walk(func(n *dom.Node) bool {
		if !n.IsText() && s.holds(n, nil) {
			count++
		}
		return true
	})
	return count
}
