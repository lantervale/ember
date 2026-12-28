package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

// StyledElement is an element as the last Compute of a Transitions styled it: what
// a reader of its values asks, without the tree. The zero one is no element.
type StyledElement struct {
	t *Transitions
	n *dom.Node
}

// Element is n as the last Compute styled it, the zero StyledElement for a text
// node and for an element Compute has not styled. One that stands under an element that
// hides it is as Compute would style it, worked out when it is asked.
func (t *Transitions) Element(n *dom.Node) StyledElement {
	if !t.ready(n) {
		return StyledElement{}
	}

	return StyledElement{t: t, n: n}
}

// Styled reports whether e is an element.
func (e StyledElement) Styled() bool { return e.n != nil }

// Style is the style its declarations give it.
func (e StyledElement) Style() *computed.Computed {
	var st *computed.Computed
	e.t.placing(e.n, func() { st = dom.Data(e.n).Style })

	return st
}

// Applying are the declarations that apply to it, least important first.
func (e StyledElement) Applying() []Found {
	if !e.Styled() {
		return nil
	}

	var found []Found
	e.t.placing(e.n, func() { found = e.t.inspect(e.n).found(e.n) })

	return found
}

// Inspected is what reading its values starts from.
func (e StyledElement) Inspected() *InspectedElement {
	var inspected *InspectedElement
	e.t.placing(e.n, func() { inspected = e.t.inspectElement(e.n) })

	return inspected
}

// InspectedPseudo is inspected for its pseudo-element pseudo.
func (e StyledElement) InspectedPseudo(pseudo string) *InspectedElement {
	var inspected *InspectedElement
	e.t.placing(e.n, func() { inspected = e.t.inspectPseudo(e.n, pseudo) })

	return inspected
}

// MovingStyle is the style it shows while a transition or an animation of it moves
// the longhand name, false while none does.
func (e StyledElement) MovingStyle(name string) (*computed.Computed, bool) {
	place, known := properties.Index[name]
	if !known || !e.t.moving(e.n, place) {
		return nil, false
	}

	return shownOf(e.n), true
}
