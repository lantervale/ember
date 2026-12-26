package selector

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/selectors"
)

// Selector names elements by what they are and where they stand. Any, Tag, Class
// and ID begin one; its methods ask for more of the element (Class, ID, Attr,
// Is, Where, Not, Has), for a state of it (Hover, Focus, Checked, Disabled) or
// for its place (FirstChild, NthChild, Empty), or go on to another (Child,
// Descendant, Next, Later), each returning a new selector. Before, After,
// Selection and the other parts of an element end it, as a PseudoElement:
//
//	selector.Tag("a").Class("external")
//	selector.ID("menu").Child(selector.Class("item").Not(selector.Class("off")))
//	selector.Tag("button").Hover().Not(selector.Any().Disabled())
//	selector.Class("item").Hover().Before()
type Selector = selectors.Selector

// Compound is the part of a selector about one element, between two
// combinators, as Selector.Compounds reads it back.
type Compound = selectors.Compound

// Specificity is a selector's weight: its ids, then its classes, then its types.
type Specificity = selectors.Specificity

// Combinator joins the parts of a selector: Selector.Has takes one, and
// Selector.Combinators reads them back.
type Combinator = selectors.Combinator

const (
	Descendant = selectors.Descendant
	Child      = selectors.Child
	// Next is the element right after another, and Later any after it under the
	// same parent.
	Next  = selectors.Next
	Later = selectors.Later
)

// Direction is the way text runs, as Selector.Dir takes it.
type Direction = computed.Direction

const (
	LTR = computed.LTR
	RTL = computed.RTL
)

// Any selects every element, * in CSS.
//
//go:noinline
func Any() Selector { return selectors.Any() }

// Tag selects the elements of the name, whatever its case.
//
//go:noinline
func Tag(name string) Selector { return selectors.Tag(name) }

// Class selects the elements with the class, .name in CSS.
//
//go:noinline
func Class(name string) Selector { return selectors.Class(name) }

// ID selects the element with the id, #name in CSS.
//
//go:noinline
func ID(name string) Selector { return selectors.ID(name) }
