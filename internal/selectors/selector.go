package selectors

import (
	"math/bits"

	"github.com/lantervale/ember/internal/dom"
)

// Specificity is a selector's (ids, classes, types) weight, compared in
// that order.
type Specificity [3]int

// Less reports whether s weighs less than o.
func (s Specificity) Less(o Specificity) bool {
	for i := range s {
		if s[i] != o[i] {
			return s[i] < o[i]
		}
	}
	return false
}

func (s Specificity) add(o Specificity) Specificity {
	return Specificity{s[0] + o[0], s[1] + o[1], s[2] + o[2]}
}

// Combinator joins two compound selectors.
type Combinator uint8

const (
	Descendant Combinator = iota
	Child
	// Next is a + b, b the element right after a, and Later a ~ b, b any
	// element after a under the same parent.
	Next
	Later
)

func (c Combinator) String() string {
	return [...]string{" ", " > ", " + ", " ~ "}[c]
}

// Sibling reports whether c joins siblings.
func (c Combinator) Sibling() bool { return c == Next || c == Later }

// Selector is a complex selector: compounds joined by combinators, read
// left to right; combinators[i] joins compounds[i] and compounds[i+1].
type Selector struct {
	compounds   []Compound
	combinators []Combinator
	specificity Specificity
	// pseudoElement is the selector's pseudo-element, without its colons
	// ("before" for ::before and :before, "part" for ::part(x)); Matches
	// then tests the element it belongs to.
	pseudoElement string
	// pseudoArgs is what a functional pseudo-element was given, as written.
	pseudoArgs string
	// tail is what follows a ::part() or another that something may follow, as written: the
	// pseudo-classes and the pseudo-element it may have.
	tail string
	// inactive is a ::selection's :window-inactive: it matches only while
	// the Document's window is not the active one.
	inactive bool
	// part is the states a scrollbar part's pseudo-classes ask for.
	part PartState
	// native is the user agent's :-ember-native: the rule draws a
	// control's own look, and holds only while its appearance isn't none.
	native bool
	// plain is the user agent's :-ember-plain: the rule draws a control's
	// frame, which holds while the page sets neither its border nor its background.
	plain bool
	// baseSelect is the user agent's :-ember-base-select: the rule holds
	// only for a select of appearance base-select.
	baseSelect bool
}

// Complex is what a complex selector is made of: Combinators[i] joins
// Compounds[i] and Compounds[i+1].
type Complex struct {
	Compounds   []Compound
	Combinators []Combinator
	// PseudoElement is named without its colons, and PseudoArguments is what a
	// functional one was given, as written.
	PseudoElement, PseudoArguments string
	// Tail is what follows a ::part() or another that something may follow, as written.
	Tail string
	// Parts are the states a scrollbar's part is asked to be in.
	Parts PartState
	// Inactive is a ::selection's :window-inactive.
	Inactive bool
	// Native, Plain and BaseSelect are the user agent's own pseudo-classes, NativeClass,
	// PlainClass and BaseSelectClass.
	Native, Plain, BaseSelect bool
}

// NewSelector is the selector of the parts c.
func NewSelector(c Complex) Selector {
	s := Selector{
		compounds:     c.Compounds,
		combinators:   c.Combinators,
		pseudoElement: c.PseudoElement,
		pseudoArgs:    c.PseudoArguments,
		tail:          c.Tail,
		inactive:      c.Inactive,
		part:          c.Parts,
		native:        c.Native,
		plain:         c.Plain,
		baseSelect:    c.BaseSelect,
	}
	s.specificity = s.weight()

	return s
}

// Relative is s from the element a :has() is on, which lead joins it to.
func Relative(lead Combinator, s Selector) Selector {
	scope := Compound{pseudos: []PseudoClass{{kind: KindScope}}}
	s.compounds = append([]Compound{scope}, s.compounds...)
	s.combinators = append([]Combinator{lead}, s.combinators...)

	return s
}

// Compounds are the compound selectors of s, read left to right: the last is of
// the elements s selects.
func (s Selector) Compounds() []Compound { return s.compounds }

// Combinators join the compounds of s, each the one at its place and the next.
func (s Selector) Combinators() []Combinator { return s.combinators }

// Specificity is the weight of s.
func (s Selector) Specificity() Specificity { return s.specificity }

// PseudoElement is the pseudo-element of s, without its colons, empty for none.
func (s Selector) PseudoElement() string { return s.pseudoElement }

// SubjectCompound is the compound of the elements s selects, its last.
func SubjectCompound(s Selector) *Compound { return &s.compounds[len(s.compounds)-1] }

// WhileInactive reports whether s holds only while the window is not the active
// one.
func WhileInactive(s Selector) bool { return s.inactive }

// PartStates are the states s asks a scrollbar's part to be in.
func PartStates(s Selector) PartState { return s.part }

// OfNativeLook reports whether s holds only while its control draws its own
// look.
func OfNativeLook(s Selector) bool { return s.native }

// OfPlainLook reports whether s holds only while its control draws its own look and
// the page sets neither its border nor its background.
func OfPlainLook(s Selector) bool { return s.plain }

// OfBaseSelect reports whether s holds only for a select of appearance
// base-select.
func OfBaseSelect(s Selector) bool { return s.baseSelect }

// Matches reports whether the element e matches s, a :scope in it
// being the root element.
func (s Selector) Matches(e *dom.Node) bool {
	return s.matchFrom(len(s.compounds)-1, e, nil, nil)
}

// MatchesIn reports whether the element e matches s with :scope the
// element root, as in an @scope rule rooted there.
func (s Selector) MatchesIn(e, root *dom.Node) bool {
	return s.matchFrom(len(s.compounds)-1, e, root, nil)
}

// matchFrom reports whether e matches s's compounds up to i, :scope
// being scope (the root element for nil); ancestors are looked for no
// higher than top, a relative selector's scope's parent, under which
// all it matches lies.
func (s Selector) matchFrom(i int, e, scope, top *dom.Node) bool {
	if !s.compounds[i].matches(e, scope) {
		return false
	}
	if i == 0 {
		return true
	}
	switch s.combinators[i-1] {
	case Child:
		p := dom.ParentOf(e)
		return p != nil && s.matchFrom(i-1, p, scope, top)
	case Next, Later:
		for before := dom.PreviousSibling(e); before != nil; before = dom.PreviousSibling(before) {
			if before.IsText() {
				continue
			}
			if s.matchFrom(i-1, before, scope, top) {
				return true
			}
			if s.combinators[i-1] == Next {
				return false
			}
		}
		return false
	case Descendant:
	}
	for p := dom.ParentOf(e); p != nil && p != top; p = dom.ParentOf(p) {
		if s.matchFrom(i-1, p, scope, top) {
			return true
		}
	}
	return false
}

func matchesAny(sels []Selector, e, scope *dom.Node) bool {
	for _, s := range sels {
		if s.matchFrom(len(s.compounds)-1, e, scope, nil) {
			return true
		}
	}
	return false
}

// below reports whether fn holds for an element under n.
func below(n *dom.Node, fn func(*dom.Node) bool) bool {
	for c := range dom.ChildrenOf(n) {
		if !c.IsText() && (fn(c) || below(c, fn)) {
			return true
		}
	}
	return false
}

// weight is the selector's specificity: its compounds', a pseudo-element's, and
// a ::selection's :window-inactive.
func (s *Selector) weight() Specificity {
	var sp Specificity
	for _, c := range s.compounds {
		sp = sp.add(c.weight())
	}
	if s.pseudoElement != "" {
		sp[2]++
	}
	if s.inactive {
		sp[1]++
	}
	sp[1] += bits.OnesCount16(uint16(s.part))
	if s.native {
		sp[1]++
	}
	if s.plain {
		sp[1]++
	}
	if s.baseSelect {
		sp[1]++
	}
	if s.pseudoElement == BeforeMarker || s.pseudoElement == AfterMarker {
		sp[2]++
	}
	return sp
}
