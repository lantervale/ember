package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// filterAncestors has a restyle keep an ancestors filter; the tests
// turn it off to match every selector in full.
//
//nolint:gochecknoglobals // a switch for the tests
var filterAncestors = true

// ancestorBits is the size of an ancestors filter, in counters, as a
// power of two.
const ancestorBits = 12

// ancestors is a counting Bloom filter of the type names, ids and classes
// of the elements above the one being restyled, as a browser keeps one:
// a selector naming an ancestor none of them has is turned down without
// walking up the tree. A rule matching an element of a long page is most
// often such a one, as Wikipedia's that read a class of html it hasn't
// (.skin-theme-clientpref-night .x).
//
// The restyler pushes an element before visiting its children and pops it
// after, so while top is an element's parent, what was pushed is that
// element's ancestors. Its answer is only ever "no" or "maybe": a maybe
// is matched as without the filter.
type ancestors struct {
	counts [1 << ancestorBits]uint8
	// top is the element pushed last, whose children the filter is for;
	// stack holds the hashes each element pushed added, in order, and
	// marks where each element's start.
	top   *dom.Node
	nodes []*dom.Node
	stack []uint32
	marks []int
}

// slots are the two counters of the filter a hash stands for.
func slots(h uint32) (uint32, uint32) {
	const mask = 1<<ancestorBits - 1
	return h & mask, h >> ancestorBits & mask
}

// push files n's type name, id and classes; n's children are the
// elements the filter answers for until it is popped.
func (a *ancestors) push(n *dom.Node) {
	a.marks = append(a.marks, len(a.stack))
	a.nodes = append(a.nodes, a.top)
	a.top = n
	name := n.TagName()
	if dom.TagOf(n) == dom.Unknown {
		name = selectors.ASCIILower(name) // as a selector's Type gives it
	}
	a.add(dom.NameHash('t', name))
	if n.ID() != "" {
		a.add(dom.IDHash(n))
	}
	for _, c := range dom.ClassesOf(n) {
		a.add(c.Hash)
	}
}

// addChanged files the ids and classes among changed, the keys of what changed on the
// element pushed last (dom.Pipeline.Changed).
func (a *ancestors) addChanged(changed []string) {
	for _, key := range changed {
		if id, ok := strings.CutPrefix(key, "#"); ok {
			a.add(dom.NameHash('i', id))
		}
		if class, ok := strings.CutPrefix(key, "."); ok {
			a.add(dom.NameHash('c', class))
		}
	}
}

func (a *ancestors) add(h uint32) {
	a.stack = append(a.stack, h)
	i, j := slots(h)
	// A counter that would overflow stays full: the filter then only
	// says maybe more often.
	if a.counts[i] < 255 {
		a.counts[i]++
	}
	if a.counts[j] < 255 {
		a.counts[j]++
	}
}

// pop takes out what the last push filed.
func (a *ancestors) pop() {
	from := a.marks[len(a.marks)-1]
	a.marks = a.marks[:len(a.marks)-1]
	for _, h := range a.stack[from:] {
		i, j := slots(h)
		if a.counts[i] < 255 {
			a.counts[i]--
		}
		if a.counts[j] < 255 {
			a.counts[j]--
		}
	}
	a.stack = a.stack[:from]
	a.top = a.nodes[len(a.nodes)-1]
	a.nodes = a.nodes[:len(a.nodes)-1]
}

// mayHave reports whether some ancestor may have every name hs stands for;
// false only when one of them is on none.
func (a *ancestors) mayHave(hs []uint32) bool {
	for _, h := range hs {
		i, j := slots(h)
		if a.counts[i] == 0 || a.counts[j] == 0 {
			return false
		}
	}
	return true
}

// ancestorHashes are the names sel's compounds require of the subject's
// ancestors: those of the compounds it reaches from its subject through
// child and descendant combinators alone, each of which must be one of
// them.
func ancestorHashes(sel selectors.Selector) []uint32 {
	var out []uint32
	for i := len(sel.Compounds()) - 2; i >= 0; i-- {
		if k := sel.Combinators()[i]; k != selectors.Child && k != selectors.Descendant {
			break
		}
		c := &sel.Compounds()[i]
		if selectors.Nests(c) {
			break
		}
		if name := c.Type(); name != "" {
			out = append(out, dom.NameHash('t', name))
		}
		for _, id := range c.IDs() {
			out = append(out, dom.NameHash('i', id))
		}
		for _, cl := range c.Classes() {
			out = append(out, dom.NameHash('c', cl))
		}
	}
	return out
}
