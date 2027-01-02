package selectors

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// PseudoKind says which pseudo-class one is.
type PseudoKind uint8

const (
	KindState PseudoKind = iota
	KindFirstChild
	KindLastChild
	KindRoot
	KindNot
	KindNthChild
	// KindLink is :link and :any-link, an a or an area with an href, and
	// KindVisited :visited, which nothing is: ui keeps no history.
	KindLink
	KindVisited
	// KindShadow is :host, :host(), :host-context() and :has-slotted(),
	// the pseudo-classes of shadow trees, which ui has none of: nothing
	// matches them, and a ::part() may not have them.
	KindShadow
	// KindIs is :is(), and KindWhere :where(), which weighs nothing.
	KindIs
	KindWhere
	// KindEnabled is a control that is not disabled.
	KindEnabled
	KindOnlyChild
	KindNthLastChild
	KindFirstOfType
	KindLastOfType
	KindOnlyOfType
	KindNthOfType
	KindNthLastOfType
	// KindHas is :has(), whose selectors start at KindScope, the
	// element :has() is tested on.
	KindHas
	KindScope
	KindLang
	KindReadOnly
	KindReadWrite
	// KindIndeterminate is a control in that state, or a progress with
	// no value; KindRequired and KindOptional a control by its
	// required attribute; KindDir an element by its direction.
	KindIndeterminate
	KindRequired
	KindOptional
	KindDir
	// KindListBox is ui's own :-ember-listbox, a select shown as a
	// listbox, as Chrome's :-internal-list-box.
	KindListBox
	// KindHeading is :heading, an h1 to h6, and :heading() one of the
	// levels it was given.
	KindHeading
	// KindNever is a pseudo-class a browser has and nothing in ui is ever in, as
	// :fullscreen.
	KindNever
	// KindDefined is :defined: every element but one of a name of the page's own that no class
	// has built (dom.IsDefined).
	KindDefined
)

// PseudoClass is a pseudo-class of a compound, with what it was given.
type PseudoClass struct {
	kind  PseudoKind
	state dom.State
	// sels are what :not(), :is() and :where() were given, :has()'s
	// relative selectors, each led by a compound of KindScope, and the S of
	// an :nth-child(… of S) or an :nth-last-child(… of S), nil without one.
	sels []Selector
	// a and b are :nth-child(An+B)'s, and the other :nth-'s.
	a, b int
	// lang is the range :lang() was given, dir the direction :dir()
	// was, in lower case.
	lang, dir string
	// levels are the heading levels :heading() was given.
	levels []int
	// name is that of a KindNever, with what it was given.
	name string
	// named is a :scope as written, which weighs as a class; the one
	// leading :has()'s selectors weighs nothing.
	named bool
}

// Pseudo is the pseudo-class of the kind, given nothing.
func Pseudo(kind PseudoKind) PseudoClass { return PseudoClass{kind: kind} }

// Never is the pseudo-class name, with what it is given, that nothing is ever in.
func Never(name string) PseudoClass { return PseudoClass{kind: KindNever, name: name} }

// InState is the pseudo-class of the elements in the state.
func InState(state dom.State) PseudoClass { return PseudoClass{kind: KindState, state: state} }

// Nth is the pseudo-class of the elements at the places a·n+b, counted as kind
// has it.
func Nth(kind PseudoKind, a, b int) PseudoClass { return PseudoClass{kind: kind, a: a, b: b} }

// NthOf is Nth counted among the siblings that match one of sels, for a KindNthChild or a
// KindNthLastChild. The element must match one too.
func NthOf(kind PseudoKind, a, b int, sels []Selector) PseudoClass {
	return PseudoClass{kind: kind, a: a, b: b, sels: sels}
}

// Holding is the pseudo-class given selectors: KindIs, KindWhere, KindNot, or
// KindHas with Relative ones.
func Holding(kind PseudoKind, sels []Selector) PseudoClass {
	return PseudoClass{kind: kind, sels: sels}
}

// InLanguage is :lang() of a language range.
func InLanguage(tag string) PseudoClass { return PseudoClass{kind: KindLang, lang: tag} }

// InDirection is :dir() of a direction, ltr or rtl.
func InDirection(dir string) PseudoClass {
	return PseudoClass{kind: KindDir, dir: ASCIILower(dir)}
}

// OfLevels is :heading() of the levels, of any for none.
func OfLevels(levels []int) PseudoClass { return PseudoClass{kind: KindHeading, levels: levels} }

// ScopeElement is :scope as written, which weighs as a class.
func ScopeElement() PseudoClass { return PseudoClass{kind: KindScope, named: true} }

// Kind says which pseudo-class p is.
func (p *PseudoClass) Kind() PseudoKind { return p.kind }

// Name is the name of p, a KindNever, with what it was given.
func (p *PseudoClass) Name() string { return p.name }

// State is the state p asks for, a KindState.
func (p *PseudoClass) State() dom.State { return p.state }

// Selectors are what p was given, :has()'s from the element it is on.
func (p *PseudoClass) Selectors() []Selector { return p.sels }

// Places are the a and b of the places a·n+b p asks for.
func (p *PseudoClass) Places() (int, int) { return p.a, p.b }

// ReadsTree reports whether p asks where the element stands in the tree, or
// what is in it.
func (p *PseudoClass) ReadsTree() bool {
	switch p.kind {
	case KindFirstChild, KindLastChild, KindRoot, KindNthChild, KindOnlyChild, KindNthLastChild, KindFirstOfType,
		KindLastOfType, KindOnlyOfType, KindNthOfType, KindNthLastOfType, KindHas, KindScope:
		return true
	case KindState:
		return p.state == dom.Empty
	case KindNot, KindLink, KindVisited, KindShadow, KindIs, KindWhere, KindEnabled, KindLang, KindReadOnly,
		KindReadWrite, KindIndeterminate, KindRequired, KindOptional, KindDir, KindListBox, KindHeading,
		KindNever, KindDefined:
	}

	return false
}

// namesOne reports whether e is named by the subject of one of the
// selectors an :is() or a :where() holds; any other pseudo-class names
// every element.
func (p *PseudoClass) namesOne(e *dom.Node) bool {
	if p.kind != KindIs && p.kind != KindWhere {
		return true
	}

	return slices.ContainsFunc(p.sels, func(s Selector) bool {
		subject := &s.compounds[len(s.compounds)-1]

		return subject.nesting || Names(subject, e)
	})
}

//nolint:gocyclo,cyclop,funlen // one case per pseudo-class
func (p *PseudoClass) matches(e, scope *dom.Node) bool {
	switch p.kind {
	case KindState:
		return dom.StateOf(e).Has(p.state)
	case KindFirstChild:
		return edgeChild(e, 1)
	case KindLastChild:
		return edgeChild(e, -1)
	case KindRoot:
		return dom.IsPageRoot(e)
	case KindLink:
		return dom.IsLink(e)
	case KindVisited, KindShadow, KindNever:
		return false
	case KindNthChild:
		if p.counts() {
			place, _ := placeOf(p.sels, e, scope)

			return nth(p.a, p.b, place)
		}
		return nth(p.a, p.b, childIndex(e))
	case KindNot:
		return !matchesAny(p.sels, e, scope)
	case KindIs, KindWhere:
		return matchesAny(p.sels, e, scope)
	case KindEnabled:
		return control(e) && !dom.StateOf(e).Has(dom.Disabled)
	case KindOnlyChild:
		return edgeChild(e, 1) && edgeChild(e, -1)
	case KindNthLastChild:
		if p.counts() {
			_, fromLast := placeOf(p.sels, e, scope)

			return nth(p.a, p.b, fromLast)
		}
		return nth(p.a, p.b, placeAmong(e, -1, false))
	case KindFirstOfType:
		return placeAmong(e, 1, true) == 1
	case KindLastOfType:
		return placeAmong(e, -1, true) == 1
	case KindOnlyOfType:
		return placeAmong(e, 1, true) == 1 && placeAmong(e, -1, true) == 1
	case KindNthOfType:
		return nth(p.a, p.b, placeAmong(e, 1, true))
	case KindNthLastOfType:
		return nth(p.a, p.b, placeAmong(e, -1, true))
	case KindHas:
		return hasOnce(p.sels, e)
	case KindLang:
		return langMatches(Language(e), p.lang)
	case KindReadOnly:
		return !editable(e)
	case KindReadWrite:
		return editable(e)
	case KindIndeterminate:
		return dom.StateOf(e).Has(dom.Indeterminate) || dom.BehaviourOf(e) == dom.ShowsProgress && !hasAttr(e, "value")
	case KindRequired:
		return required(e)
	case KindOptional:
		return field(e) && !required(e)
	case KindDir:
		return directionOf(e) == p.dir
	case KindListBox:
		return dom.ListBox(e)
	case KindHeading:
		return headingMatches(e, p.levels)
	case KindScope:
		if scope == nil {
			return dom.ParentOf(e) == nil
		}
		return e == scope
	case KindDefined:
		return dom.IsDefined(e)
	}
	return true
}
