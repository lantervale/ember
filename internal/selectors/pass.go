package selectors

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/internal/dom"
)

// pass remembers through one restyle pass what the tree, which stands
// still through it, answers: what has() answered for an anchor, as a
// rule's :has() on an ancestor is asked once per subject under it,
// 25,000 times for 25,000 spans; and an element's place among its
// siblings, which a sibling combinator asks of each of them, found once
// for them all. Outside a pass (a script's query between two changes)
// the tree is asked afresh.
//
//nolint:gochecknoglobals // one restyle pass runs at a time
var pass = struct {
	sync.Mutex
	depth   int
	answers map[hasKey]bool
	places  map[*dom.Node]int
	// evaluated counts the answers has() worked out, and searched the
	// places looked for one by one among many siblings outside a pass,
	// for the tests of the memo.
	evaluated int
	searched  int
}{}

// hasKey names a question to has(): its anchor and its relative selectors.
type hasKey struct {
	anchor *dom.Node
	rels   *Selector
}

// BeginPass opens a restyle pass, through which the tree's answers are
// remembered; EndPass closes it and forgets them.
func BeginPass() {
	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		pass.answers = map[hasKey]bool{}
		pass.places = map[*dom.Node]int{}
	}
	pass.depth++
}

func EndPass() {
	pass.Lock()
	defer pass.Unlock()

	pass.depth--
	if pass.depth == 0 {
		pass.answers = nil
		pass.places = nil
	}
}

// fewSiblings is the family size up to which an element's place is
// looked for among its siblings each time, cheaper than remembering it.
const fewSiblings = 8

// placeOf is e's place among kids, its parent's children: during a pass,
// once e's family is large, the places of them all are worked out at
// once and remembered.
func placeOf(kids []*dom.Node, e *dom.Node) int {
	if len(kids) <= fewSiblings {
		return slices.Index(kids, e)
	}

	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		pass.searched++
		return slices.Index(kids, e)
	}
	if place, known := pass.places[e]; known {
		return place
	}
	for i, k := range kids {
		pass.places[k] = i
	}
	return pass.places[e]
}

// hasOnce is has(rels, a), answered from the pass's memory when it was
// asked before in this restyle pass. With no selector left, each naming an
// element ui has none of, it matches nothing.
func hasOnce(rels []Selector, a *dom.Node) bool {
	if len(rels) == 0 {
		return false
	}

	key := hasKey{anchor: a, rels: &rels[0]}

	pass.Lock()
	answered, known := pass.answers[key]
	remembering := pass.depth > 0
	pass.Unlock()
	if known {
		return answered
	}

	answered = has(rels, a)

	pass.Lock()
	pass.evaluated++
	if remembering && pass.answers != nil {
		pass.answers[key] = answered
		traceAnswer(key, answered)
	}
	pass.Unlock()
	return answered
}

// has reports whether one of rels, relative selectors, matches an element
// below or after a.
func has(rels []Selector, a *dom.Node) bool {
	for _, r := range rels {
		last := len(r.compounds) - 1
		match := func(e *dom.Node) bool { return r.matchFrom(last, e, a, a.Parent()) }
		if !r.combinators[0].Sibling() {
			if last == 1 && r.combinators[0] == Child {
				if slices.ContainsFunc(a.Children(), func(c *dom.Node) bool { return !c.IsText() && match(c) }) {
					return true
				}
			} else if below(a, match) {
				return true
			}
			continue
		}
		p := a.Parent()
		if p == nil {
			continue
		}
		// The element after a that the relative selector's sibling
		// combinators lead to is the k-th, or one further on past a ~.
		k, later := 0, false
		for _, c := range r.combinators {
			if !c.Sibling() {
				break
			}
			k++
			later = later || c == Later
		}
		deep := k < len(r.combinators)
		n := 0
		for _, c := range p.Children()[placeOf(p.Children(), a)+1:] {
			if c.IsText() {
				continue
			}
			if n++; n < k {
				continue
			}
			if match(c) || deep && below(c, match) {
				return true
			}
			if !later {
				break
			}
		}
	}
	return false
}

// Evaluated is how many answers to a :has() were worked out so far, and
// Searched how many places among many siblings were looked for one by one,
// outside a pass, for the tests of the memory.
func Evaluated() int {
	pass.Lock()
	defer pass.Unlock()

	return pass.evaluated
}

func Searched() int {
	pass.Lock()
	defer pass.Unlock()

	return pass.searched
}
