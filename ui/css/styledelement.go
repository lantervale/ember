//ember:token-free
package css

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
// node and for an element Compute has not styled.
func (t *Transitions) Element(n *dom.Node) StyledElement {
	if !t.ready(n) {
		return StyledElement{}
	}

	return StyledElement{t: t, n: n}
}

// styled reports whether e is an element.
func (e StyledElement) styled() bool { return e.n != nil }

// style is the style its declarations give it.
func (e StyledElement) style() *computed.Computed { return dom.Data(e.n).Style }

// applying are the declarations that apply to it, least important first.
func (e StyledElement) applying() []found {
	if !e.styled() {
		return nil
	}

	return e.t.inspect(e.n).found(e.n)
}

// inspected is what reading its values starts from.
func (e StyledElement) inspected() *inspectedElement { return e.t.inspectElement(e.n) }

// inspectedPseudo is inspected for its pseudo-element pseudo.
func (e StyledElement) inspectedPseudo(pseudo string) *inspectedElement {
	return e.t.inspectPseudo(e.n, pseudo)
}

// movingStyle is the style it shows while a transition or an animation of it moves
// the longhand name, false while none does.
func (e StyledElement) movingStyle(name string) (*computed.Computed, bool) {
	place, known := properties.Index[name]
	if !known || !e.t.moving(e.n, place) {
		return nil, false
	}

	return shownOf(e.n), true
}
