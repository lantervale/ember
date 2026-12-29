package selectors

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// countKey names a question of an :nth-child(… of S): the parent whose children it counts, the
// selectors S, by the first, and the :scope they are matched with.
type countKey struct {
	parent, scope *dom.Node
	sels          *Selector
}

// countedChildren are the places, from 1, of the children counted.
type countedChildren map[*dom.Node]int

// placeOf is the place of e among its siblings that match one of sels, from the first of them
// and from the last, each from 1: 0 where e matches none, or has no parent. During a pass the
// places of a large family are worked out once for them all.
func placeOf(sels []Selector, e, scope *dom.Node) (int, int) {
	if !dom.IsChild(e) {
		return 0, 0
	}

	parent := dom.ParentOf(e)
	key := countKey{parent: parent, scope: scope, sels: &sels[0]}
	remembering := false
	if dom.ChildCount(parent) > fewSiblings {
		pass.Lock()
		counted, known := pass.counted[key]
		remembering = pass.depth > 0
		pass.Unlock()

		if known {
			return counted.placeOf(e)
		}
	}

	counts := func(c *dom.Node) bool {
		return slices.ContainsFunc(sels, func(s Selector) bool {
			return s.pseudoElement == "" && s.matchFrom(len(s.compounds)-1, c, scope, nil)
		})
	}
	if !counts(e) {
		return 0, 0
	}

	counted := countedChildren{}
	for c := range dom.ChildrenOf(parent) {
		if !c.IsText() && counts(c) {
			counted[c] = len(counted) + 1
		}
	}

	if remembering {
		pass.Lock()
		if pass.counted != nil {
			pass.counted[key] = counted
		}
		pass.Unlock()
	}

	return counted.placeOf(e)
}

func (c countedChildren) placeOf(e *dom.Node) (int, int) {
	place := c[e]
	if place == 0 {
		return 0, 0
	}

	return place, len(c) - place + 1
}
