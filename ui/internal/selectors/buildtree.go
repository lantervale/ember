package selectors

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// Root asks for the element to be the one with none above it.
func (s Selector) Root() Selector { return s.with(Pseudo(KindRoot)) }

// Scope asks for the element to be the root of the rule's scope, and with no
// scope the root of the document.
func (s Selector) Scope() Selector { return s.with(ScopeElement()) }

// Empty asks for the element to hold no element and no text.
func (s Selector) Empty() Selector { return s.inState(dom.Empty) }

// FirstChild asks for the element to be the first of its parent.
func (s Selector) FirstChild() Selector { return s.with(Pseudo(KindFirstChild)) }

// LastChild asks for the element to be the last of its parent.
func (s Selector) LastChild() Selector { return s.with(Pseudo(KindLastChild)) }

// OnlyChild asks for the element to be alone in its parent.
func (s Selector) OnlyChild() Selector { return s.with(Pseudo(KindOnlyChild)) }

// NthChild asks for the element's place in its parent, from 1, to be one of
// a·n+b for n from 0: NthChild(0, 3) is the third, NthChild(2, 1) one in two
// from the first.
func (s Selector) NthChild(a, b int) Selector { return s.with(Nth(KindNthChild, a, b)) }

// NthLastChild is NthChild counted from the last.
func (s Selector) NthLastChild(a, b int) Selector { return s.with(Nth(KindNthLastChild, a, b)) }

// FirstOfType asks for the element to be the first of its type in its parent.
func (s Selector) FirstOfType() Selector { return s.with(Pseudo(KindFirstOfType)) }

// LastOfType asks for the element to be the last of its type in its parent.
func (s Selector) LastOfType() Selector { return s.with(Pseudo(KindLastOfType)) }

// OnlyOfType asks for the element to be alone of its type in its parent.
func (s Selector) OnlyOfType() Selector { return s.with(Pseudo(KindOnlyOfType)) }

// NthOfType is NthChild counted among the elements of the same type.
func (s Selector) NthOfType(a, b int) Selector { return s.with(Nth(KindNthOfType, a, b)) }

// NthLastOfType is NthOfType counted from the last.
func (s Selector) NthLastOfType(a, b int) Selector { return s.with(Nth(KindNthLastOfType, a, b)) }

// Link asks for the element to be a link: to have an href.
func (s Selector) Link() Selector { return s.with(Pseudo(KindLink)) }

// Lang asks for the element's language to be the one of the tag, or a kind of
// it: en takes en-GB.
func (s Selector) Lang(tag string) Selector { return s.with(InLanguage(tag)) }

// Dir asks for the element's text to run in the direction.
func (s Selector) Dir(direction computed.Direction) Selector {
	dir := dirLTR
	if direction == computed.RTL {
		dir = dirRTL
	}

	return s.with(InDirection(dir))
}

// Heading asks for the element to be a heading of one of the levels, of any
// level for none.
func (s Selector) Heading(levels ...int) Selector { return s.with(OfLevels(slices.Clone(levels))) }
