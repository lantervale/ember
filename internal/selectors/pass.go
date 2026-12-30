package selectors

import (
	"sync"

	"github.com/lantervale/ember/internal/dom"
)

// pass remembers through one restyle pass what the tree, which stands
// still through it, answers: what has() answered for an anchor, as a
// rule's :has() on an ancestor is asked once per subject under it,
// 25,000 times for 25,000 spans; and an element's place among its
// siblings, which :nth-child() asks of each of them, found once for
// them all. Outside a pass (a script's query between two changes)
// the tree is asked afresh.
//
//nolint:gochecknoglobals // one restyle pass runs at a time
var pass = struct {
	sync.Mutex
	depth   int
	answers map[hasKey]bool
	places  map[*dom.Node]int
	// counted are the children of an element that an :nth-child(… of S) counts, in order.
	counted map[countKey]countedChildren
	// restyled is the root of the tree whose elements keep their answers
	// (KeepAnswers), nil for none.
	restyled *dom.Node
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
// remembered; EndPass closes it and forgets them, once no other is open.
// While another Document restyles, two passes one after the other share
// that memory, so a tree changed between them is to be restyled in
// between, as every read of a Document does: BeginRestyle waits its turn
// and starts with none.
func BeginPass() {
	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		forget()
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
		pass.counted = nil
	}
}

// restyling is held through a restyle, so that two documents restyled at once take turns.
//
//nolint:gochecknoglobals // one restyle runs at a time
var restyling sync.Mutex

// BeginRestyle is BeginPass for a restyle, which starts with no answer: one under way
// around it may be of another document, changed since. It returns what ends it. A pass still
// open then, begun before it or during it by another document, goes on with no answer too.
func BeginRestyle() func() {
	restyling.Lock()

	pass.Lock()
	defer pass.Unlock()

	forget()
	pass.depth++

	return func() {
		defer restyling.Unlock()

		pass.Lock()
		defer pass.Unlock()

		pass.restyled = nil
		pass.depth--
		if pass.depth == 0 {
			pass.answers, pass.places, pass.counted = nil, nil, nil
			return
		}
		forget()
	}
}

// forget has the pass, which is locked, remember nothing yet.
func forget() {
	pass.answers = map[hasKey]bool{}
	pass.places = map[*dom.Node]int{}
	pass.counted = map[countKey]countedChildren{}
}

// fewSiblings is the family size up to which an element's place is
// looked for among its siblings each time, cheaper than remembering it.
const fewSiblings = 8

// childIndex is e's place among its parent's element children, from 1; 0 without a parent.
// During a pass, once e's family is large, the places of them all are worked out at once
// and remembered.
func childIndex(e *dom.Node) int {
	p := dom.FamilyOf(e)
	if p == nil {
		return 0
	}
	if dom.ChildCount(p) <= fewSiblings {
		return placeAmong(e, 1, false)
	}

	pass.Lock()
	defer pass.Unlock()

	if pass.depth == 0 {
		pass.searched++
		return placeAmong(e, 1, false)
	}
	if place, known := pass.places[e]; known {
		return place
	}
	place := 0
	for c := range dom.ChildrenOf(p) {
		if !c.IsText() {
			place++
			pass.places[c] = place
		}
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
	}
	if pass.restyled != nil && rootOf(a) == pass.restyled {
		key.keep(answered)
	}
	pass.Unlock()
	return answered
}

// keptAnswers are the answers an element keeps from one restyle to the next, by the first
// of the relative selectors asked.
type keptAnswers map[*Selector]bool

// keep has the element asked keep answered.
func (k hasKey) keep(answered bool) {
	data := dom.Data(k.anchor)
	kept, _ := data.HasAnswers().(keptAnswers)
	if kept == nil {
		kept = keptAnswers{}
		data.SetHasAnswers(kept)
	}
	kept[k.rels] = answered
}

func rootOf(n *dom.Node) *dom.Node {
	for dom.ParentOf(n) != nil {
		n = dom.ParentOf(n)
	}

	return n
}

// KeepAnswers has the elements under root keep what their :has() answer until the restyle
// ends: the styles worked out in it read them.
func KeepAnswers(root *dom.Node) {
	pass.Lock()
	defer pass.Unlock()

	pass.restyled = rootOf(root)
}

// Turned reports whether has(rels, a) answers otherwise than when the styles that read it
// were worked out. Where none did, no answer is kept, and none has turned. In a restyle
// that keeps the answers it says so once: the styles are then to be worked out again
// (decision 0319).
func Turned(rels []Selector, a *dom.Node) bool {
	if len(rels) == 0 {
		return false
	}
	kept, _ := dom.Data(a).HasAnswers().(keptAnswers)
	before, asked := kept[&rels[0]]

	return asked && hasOnce(rels, a) != before
}

// ForgetAnswers drops the answers a keeps to the :has() that live does not hold.
func ForgetAnswers(a *dom.Node, live map[*Selector]bool) {
	data := dom.Data(a)
	kept, _ := data.HasAnswers().(keptAnswers)
	for rels := range kept {
		if !live[rels] {
			delete(kept, rels)
		}
	}
	if len(kept) == 0 {
		data.SetHasAnswers(nil)
	}
}

// has reports whether one of rels, relative selectors, matches an element
// below or after a.
func has(rels []Selector, a *dom.Node) bool {
	for _, r := range rels {
		last := len(r.compounds) - 1
		match := func(e *dom.Node) bool { return r.matchFrom(last, e, a, dom.ParentOf(a)) }
		if !r.combinators[0].Sibling() {
			if last == 1 && r.combinators[0] == Child {
				for c := range dom.ChildrenOf(a) {
					if !c.IsText() && match(c) {
						return true
					}
				}
			} else if below(a, match) {
				return true
			}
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
		for c := dom.NextSibling(a); c != nil; c = dom.NextSibling(c) {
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
// outside a pass, for the tests of the memory; AnswersKept is how many
// answers a keeps.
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

func AnswersKept(a *dom.Node) int {
	kept, _ := dom.Data(a).HasAnswers().(keptAnswers)

	return len(kept)
}
