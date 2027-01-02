package selectors

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// StateReads calls add for each compound of s, and of the selectors its
// pseudo-classes hold, that reads states on an element other than s's
// subject, with on the compound that
// reads them after those holding it in a pseudo-class of theirs on the same
// element, and beside set when the first combinator from it toward the subject
// is a sibling's.
func StateReads(s Selector, add func(on []*Compound, states dom.State, beside bool)) {
	readsFrom(s, nil, false, false, add)
}

// readsFrom is StateReads for a selector the compounds outer hold, whose
// subject stands above the one asked about (apart), or before it (apart
// and beside).
func readsFrom(s Selector, outer []*Compound, apart, beside bool,
	add func(on []*Compound, states dom.State, beside bool)) {
	for i := range s.compounds {
		c := &s.compounds[i]
		on, away, before := append(slices.Clip(outer), c), apart, beside
		if i < len(s.combinators) {
			on, away, before = on[len(outer):], true, s.combinators[i].Sibling()
		}
		states := StatesRead(c)
		for j := range c.pseudos {
			p := &c.pseudos[j]
			for _, n := range p.Nested() {
				readsFrom(n, on, away, before, add)
			}
		}
		if away && states != 0 {
			add(on, states, before)
		}
	}
}

// StatesRead are the states c's own pseudo-classes test, not those of the selectors they hold.
func StatesRead(c *Compound) dom.State {
	var states dom.State
	for i := range c.pseudos {
		states |= c.pseudos[i].StatesRead()
	}

	return states
}

// HoldsHas reports whether c has a :has() of its own.
func HoldsHas(c *Compound) bool {
	return slices.ContainsFunc(c.pseudos, func(p PseudoClass) bool { return p.kind == KindHas })
}

// StatesRead is the state p itself tests.
func (p *PseudoClass) StatesRead() dom.State {
	switch p.kind {
	case KindState:
		return p.state
	case KindEnabled, KindReadOnly, KindReadWrite:
		return dom.Disabled
	case KindIndeterminate:
		return dom.Indeterminate
	case KindDefined:
		return dom.Defined
	case KindFirstChild, KindLastChild, KindRoot, KindNot, KindNthChild, KindLink, KindVisited,
		KindShadow, KindIs,
		KindWhere, KindOnlyChild, KindNthLastChild, KindFirstOfType, KindLastOfType, KindOnlyOfType,
		KindNthOfType, KindNthLastOfType, KindHas, KindScope, KindLang, KindRequired, KindOptional,
		KindDir, KindListBox, KindHeading, KindNever:
	}
	return 0
}

// Nested are the selectors p holds that read the element p is on, or
// elements round it: those of :not(), :is() and :where(), not :has()'s,
// whose elements are below or after it.
func (p *PseudoClass) Nested() []Selector {
	if p.kind == KindHas {
		return nil
	}
	return p.sels
}

// CountedReads calls add for each compound that says which of its siblings an element is counted
// among: those of the S of an :nth-child(… of S) or an :nth-last-child(… of S), wherever s holds
// one. What such a compound reads on an element, when it changes, may move the count of every
// sibling of it. on is that compound, after those holding it in a pseudo-class of theirs on the
// same element.
func CountedReads(s Selector, add func(on []*Compound)) {
	for i := range s.compounds {
		pseudos := s.compounds[i].pseudos
		for j := range pseudos {
			p := &pseudos[j]
			for _, held := range p.Nested() {
				if p.counts() {
					countedFrom(held, nil, add)
				}
				CountedReads(held, add)
			}
		}
	}
}

// countedFrom is CountedReads for s, an S or a selector the compounds outer hold in one: its
// subject, and the compounds that stand on a sibling of its subject.
func countedFrom(s Selector, outer []*Compound, add func(on []*Compound)) {
	last := len(s.compounds) - 1
	for i := last; i >= 0; i-- {
		if i < last && !s.combinators[i].Sibling() {
			return
		}

		c := &s.compounds[i]
		on := []*Compound{c}
		if i == last {
			on = append(slices.Clip(outer), c)
		}
		add(on)

		for j := range c.pseudos {
			for _, held := range c.pseudos[j].Nested() {
				countedFrom(held, on, add)
			}
		}
	}
}

// counts reports whether p counts an element among those of its siblings a selector names.
func (p *PseudoClass) counts() bool {
	return (p.kind == KindNthChild || p.kind == KindNthLastChild) && len(p.sels) > 0
}

// within calls visit with each compound of the selectors the pseudo-classes of c hold
// (Nested), and of those that theirs hold.
func (c *Compound) within(visit func(*Compound)) {
	for i := range c.pseudos {
		for _, n := range c.pseudos[i].Nested() {
			for j := range n.compounds {
				held := &n.compounds[j]
				visit(held)
				held.within(visit)
			}
		}
	}
}

// beside reports whether the compound at i stands before a sibling
// combinator: what it reads on an element says what the elements after
// that one match.
func (s Selector) beside(i int) bool {
	return i < len(s.combinators) && s.combinators[i].Sibling()
}

// BesideKeys are the classes, ids and attributes s reads on an element
// before a sibling combinator, keyed as dom.Pipeline.Changed.
func BesideKeys(s Selector, add func(string)) {
	for i, c := range s.compounds {
		if s.beside(i) {
			Keys(c, add)
			c.within(func(held *Compound) { Keys(*held, add) })
		}
		for _, p := range c.pseudos {
			for _, n := range p.Nested() {
				BesideKeys(n, add)
			}
		}
	}
}

// Places are which reads of a child's place among its siblings some
// selector makes above its subject: PlaceAfter what a change before a
// child moves (:first-child, :nth-child(), :first-of-type,
// :nth-of-type()), PlaceLast whether it is last (:last-child), PlaceOnly
// whether it is alone (:only-child), and PlaceBefore what a change after
// a child moves (:nth-last-child(), the last and only of a type).
type Places uint8

const (
	PlaceAfter Places = 1 << iota
	PlaceLast
	PlaceOnly
	PlaceBefore
)

// PlacesAbove are the reads of a child's place s makes on an element other
// than its subject: in a compound above it, or in one a pseudo-class of
// those holds.
func PlacesAbove(s Selector) Places {
	var out Places
	for i, c := range s.compounds {
		above := i < len(s.compounds)-1
		if above {
			out |= placesOf(c)
			c.within(func(held *Compound) { out |= placesOf(*held) })
		}
		for _, p := range c.pseudos {
			for _, n := range p.Nested() {
				out |= PlacesAbove(n)
			}
		}
	}
	return out
}

// LastAbove calls add with each compound of s that reads :last-child on
// an element other than its subject: above it, or in a pseudo-class of
// a compound above it or of its own.
func LastAbove(s Selector, add func(*Compound)) {
	for i := range s.compounds {
		c := &s.compounds[i]
		above := i < len(s.compounds)-1
		addLast := func(read *Compound) {
			if placesOf(*read)&PlaceLast != 0 {
				add(read)
			}
		}
		if above {
			addLast(c)
			c.within(addLast)
		}
		for _, p := range c.pseudos {
			for _, n := range p.Nested() {
				LastAbove(n, add)
			}
		}
	}
}

// placesOf are the reads of its element's place among its siblings c makes.
func placesOf(c Compound) Places {
	var out Places
	for _, p := range c.pseudos {
		out |= p.place()
	}
	return out
}

// place is the read of its element's place among its siblings p makes.
func (p *PseudoClass) place() Places {
	switch p.kind {
	case KindFirstChild, KindNthChild, KindFirstOfType, KindNthOfType:
		return PlaceAfter
	case KindLastChild:
		return PlaceLast
	case KindOnlyChild:
		return PlaceOnly
	case KindNthLastChild, KindLastOfType, KindOnlyOfType, KindNthLastOfType:
		return PlaceBefore
	case KindState, KindRoot, KindNot, KindLink, KindVisited, KindShadow, KindIs, KindWhere,
		KindEnabled, KindReadOnly, KindReadWrite, KindIndeterminate, KindHas, KindScope, KindLang,
		KindRequired, KindOptional, KindDir, KindListBox, KindHeading, KindNever, KindDefined:
	}
	return 0
}

// HasSiblings reports whether s has a sibling combinator.
func HasSiblings(s Selector) bool {
	for i, c := range s.compounds {
		if s.beside(i) {
			return true
		}
		for _, p := range c.pseudos {
			if slices.ContainsFunc(p.Nested(), HasSiblings) {
				return true
			}
		}
	}
	return false
}

// AboveKeys adds the classes, ids and attributes s reads in a compound
// above its subject, keyed as dom.Pipeline.Changed: a change of those
// on an element can restyle its descendants.
func AboveKeys(s Selector, add func(string)) {
	for i, c := range s.compounds {
		above := i < len(s.compounds)-1
		if above {
			Keys(c, add)
			c.within(func(held *Compound) { Keys(*held, add) })
			continue
		}
		for _, p := range c.pseudos {
			for _, n := range p.Nested() {
				AboveKeys(n, add)
			}
		}
	}
}

// Keys are the classes, ids and attributes c reads, keyed as
// dom.Pipeline.Changed.
func Keys(c Compound, add func(string)) {
	for _, id := range c.ids {
		add("#" + id)
	}
	for _, cl := range c.classes {
		add("." + cl)
	}
	for _, a := range c.attributes {
		add("[" + a.Name())
	}
	for _, p := range c.pseudos {
		for _, k := range p.AttributesRead() {
			add(k)
		}
	}
}

// LangChanged is the key of an element's language in dom.Pipeline.Changed.
const LangChanged = dom.LangChanged

// AttributesRead are the attributes p reads, keyed as dom.Pipeline.Changed.
func (p *PseudoClass) AttributesRead() []string {
	switch p.kind {
	case KindLang:
		return []string{LangChanged}
	case KindLink:
		return []string{"[href"}
	case KindReadOnly, KindReadWrite:
		return []string{"[readonly", "[disabled", "[type", "[contenteditable"}
	case KindIndeterminate:
		return []string{"[value"}
	case KindRequired, KindOptional:
		return []string{"[required", "[type"}
	case KindDir:
		return []string{"[dir"}
	case KindListBox:
		return []string{"[multiple", "[size"}
	case KindHeading:
		return []string{HeadingOffsetChanged, HeadingResetChanged}
	case KindState, KindFirstChild, KindLastChild, KindRoot, KindNot, KindNthChild, KindShadow,
		KindVisited, KindIs, KindWhere, KindEnabled, KindOnlyChild, KindNthLastChild, KindFirstOfType,
		KindLastOfType, KindOnlyOfType, KindNthOfType, KindNthLastOfType, KindHas, KindScope,
		KindNever, KindDefined:
	}
	return nil
}

// Walk calls fn for each compound of s and of the selectors its
// pseudo-classes hold, :has()'s included.
func Walk(s Selector, fn func(c *Compound)) {
	for i := range s.compounds {
		c := &s.compounds[i]
		fn(c)
		for _, p := range c.pseudos {
			for _, n := range p.sels {
				Walk(n, fn)
			}
		}
	}
}

// AwayReads calls key and state for what s, a selector a pseudo-class
// holds, reads on an element other than its subject (its compounds before
// the last, and what they hold), and for what the selectors its subject's
// pseudo-classes hold read so: in a :has(), those may be elements above
// or beside the one the :has() is on.
func AwayReads(s Selector, key func(string), state func(dom.State)) {
	last := len(s.compounds) - 1
	for i := range s.compounds {
		c := &s.compounds[i]
		if i < last {
			Walk(Selector{compounds: s.compounds[i : i+1]}, func(c *Compound) {
				Keys(*c, key)
				for j := range c.pseudos {
					state(c.pseudos[j].StatesRead())
				}
			})
			continue
		}
		for j := range c.pseudos {
			for _, n := range c.pseudos[j].Nested() {
				AwayReads(n, key, state)
			}
		}
	}
}

// HasReads calls add for each :has() of s, and of the selectors its
// pseudo-classes hold, with the compounds the element it is tested on
// must name (as StateReads' on), and whether that element stands above
// s's subject (away) or before it (away and beside).
func HasReads(s Selector, add func(on []*Compound, rels []Selector, away, beside bool)) {
	hasFrom(s, nil, false, false, add)
}

// hasFrom is HasReads for a selector the compounds outer hold, as
// readsFrom.
func hasFrom(s Selector, outer []*Compound, apart, beside bool,
	add func(on []*Compound, rels []Selector, away, beside bool)) {
	for i := range s.compounds {
		c := &s.compounds[i]
		on, away, before := append(slices.Clip(outer), c), apart, beside
		if i < len(s.combinators) {
			on, away, before = on[len(outer):], true, s.combinators[i].Sibling()
		}
		for j := range c.pseudos {
			p := &c.pseudos[j]
			if p.kind == KindHas {
				add(on, p.sels, away, before)
			}
			holding := on
			if p.counts() {
				holding = nil // what it counts by is asked of the siblings too
			}
			for _, n := range p.Nested() {
				hasFrom(n, holding, away, before, add)
			}
		}
	}
}
