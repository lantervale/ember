package selectors

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
)

// Any selects every element, * in CSS.
func Any() Selector { return NewSelector(Complex{Compounds: []Compound{{}}}) }

// Tag selects the elements of the name, whatever its case.
func Tag(name string) Selector {
	return Any().refined(func(c *Compound) { c.setType(name) })
}

// Class selects the elements with the class, .name in CSS.
func Class(name string) Selector { return Any().Class(name) }

// ID selects the element with the id, #name in CSS.
func ID(name string) Selector { return Any().ID(name) }

// Class asks for the class too.
func (s Selector) Class(name string) Selector {
	return s.refined(func(c *Compound) {
		c.classes = append(slices.Clip(c.classes), name)
		c.classHashes = append(slices.Clip(c.classHashes), dom.NameHash('c', name))
	})
}

// ID asks for the id too.
func (s Selector) ID(name string) Selector {
	return s.refined(func(c *Compound) { c.ids = append(slices.Clip(c.ids), name) })
}

// Attr asks for what the attribute selector a does too.
func (s Selector) Attr(a Attribute) Selector {
	return s.refined(func(c *Compound) { c.attributes = append(slices.Clip(c.attributes), a) })
}

// Is asks to match one of the selectors too, and weighs as the heaviest of
// them.
func (s Selector) Is(selectors ...Selector) Selector { return s.holding(KindIs, selectors) }

// Where asks to match one of the selectors too, and weighs nothing for it.
func (s Selector) Where(selectors ...Selector) Selector { return s.holding(KindWhere, selectors) }

// Not asks to match none of the selectors.
func (s Selector) Not(selectors ...Selector) Selector { return s.holding(KindNot, selectors) }

// Has asks for an element matching one of the selectors where to says, from the
// one selected: Child and Descendant under it, Next and Later after it.
func (s Selector) Has(to Combinator, selectors ...Selector) Selector {
	relatives := make([]Selector, len(selectors))
	for i, selector := range selectors {
		relatives[i] = Relative(to, selector)
	}

	return s.holding(KindHas, relatives)
}

// Child selects the elements of to that are children of one of s, s > to in
// CSS.
func (s Selector) Child(to Selector) Selector { return s.joined(Child, to) }

// Descendant selects the elements of to under one of s.
func (s Selector) Descendant(to Selector) Selector { return s.joined(Descendant, to) }

// Next selects the elements of to right after one of s, s + to in CSS.
func (s Selector) Next(to Selector) Selector { return s.joined(Next, to) }

// Later selects the elements of to anywhere after one of s, under the same
// parent, s ~ to in CSS.
func (s Selector) Later(to Selector) Selector { return s.joined(Later, to) }

func (s Selector) holding(kind PseudoKind, selectors []Selector) Selector {
	return s.with(Holding(kind, slices.Clone(selectors)))
}

// with is s asking for the pseudo-class p too.
func (s Selector) with(p PseudoClass) Selector {
	return s.refined(func(c *Compound) { c.pseudos = append(slices.Clip(c.pseudos), p) })
}

// refined is s with its subject changed by change, and s left as it was.
func (s Selector) refined(change func(*Compound)) Selector {
	s.compounds = slices.Clone(s.compounds)

	subject := SubjectCompound(s)
	change(subject)
	subject.written = ""

	s.specificity = s.weight()

	return s
}

// joined is to with s before it. A pseudo-element ends its selector: one of s
// is left out.
func (s Selector) joined(by Combinator, to Selector) Selector {
	combinators := append(slices.Clone(s.combinators), by)

	to.compounds = slices.Concat(s.compounds, to.compounds)
	to.combinators = append(combinators, to.combinators...)
	to.specificity = to.weight()

	return to
}
