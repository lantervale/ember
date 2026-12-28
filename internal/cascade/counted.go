package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// countedRead is what a compound of the S of an :nth-child(… of S) reads: a change of it on an
// element moves the count of its siblings, before and after it, and so may change what the
// selector matches among them and under them.
type countedRead struct {
	// keys are the classes, ids and attributes, as dom.Pipeline.Changed, and states the states.
	keys   []string
	states dom.State
	// on is the compound, after those holding it in a pseudo-class of theirs on the same
	// element, and subject the selector's last.
	on      []*selectors.Compound
	subject *selectors.Compound
	rule    int
}

// movedBy reports whether what changed on e, its keys or its states, may have moved the count.
// A state is read where e has what the compounds name. A key may be one of those names, lost.
func (c *countedRead) movedBy(e *dom.Node, changed []string, moved dom.State) bool {
	if slices.ContainsFunc(c.keys, func(k string) bool { return slices.Contains(changed, k) }) {
		return true
	}
	if c.states&moved == 0 {
		return false
	}

	return !slices.ContainsFunc(c.on, func(on *selectors.Compound) bool { return !selectors.Names(on, e) })
}

// indexCounted notes in x what sel, a selector of the rule ri, reads of an element to count its
// siblings.
func (x *index) indexCounted(sel selectors.Selector, ri int) {
	selectors.CountedReads(sel, func(on []*selectors.Compound) {
		compound := on[len(on)-1]
		read := countedRead{
			states:  selectors.StatesRead(compound),
			on:      on,
			subject: selectors.SubjectCompound(sel),
			rule:    ri,
		}

		add := func(k string) {
			x.countedKeys[k] = true
			read.keys = append(read.keys, k)
		}
		selectors.Keys(*compound, add)
		if selectors.HoldsHas(compound) {
			add(":has")
		}

		x.counted = append(x.counted, read)
	})
}

// recounted adds to r.reach the subjects of the selectors that count the children of n by what
// changed on one of them. It is asked before any child is visited, as those before the one that
// changed may be counted from the last.
func (r *restyler) recounted(n *dom.Node) {
	for marked := dom.MarkedOf(n); marked.More(); {
		c := marked.Child()
		if c.IsText() {
			continue
		}

		data := dom.Data(c)
		var changed []string
		if r.dirtyOf(c, data)&dom.DirtyTree != 0 {
			changed = data.Changed
		}
		moved := movedStates(c)
		if len(changed) > 0 || moved != 0 {
			r.reachCounted(c, changed, moved)
		}
	}
}

// reachCounted adds to r.reach the subjects of the selectors whose count what changed on e may
// have moved, but those of a rule an @media has off.
func (r *restyler) reachCounted(e *dom.Node, changed []string, moved dom.State) {
	for si, s := range r.sheets {
		var off []bool
		if r.m.off != nil {
			off = r.m.off[si]
		}

		counted := indexed(s).counted
		for i := range counted {
			read := &counted[i]
			if off != nil && off[read.rule] || slices.Contains(r.reach, read.subject) {
				continue
			}
			if read.movedBy(e, changed, moved) {
				r.reach = append(r.reach, read.subject)
			}
		}
	}
}
