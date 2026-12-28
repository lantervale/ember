package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestATagAsksForItsBehaviour(t *testing.T) {
	assert.Equal(t, dom.Press, dom.NewElement(dom.Button).Behaviour())
	assert.Equal(t, dom.Labels, dom.NewElement(dom.Label).Behaviour())
	assert.Equal(t, dom.EditText, dom.NewElement(dom.Textarea).Behaviour())
	assert.Equal(t, dom.OpensModal, dom.NewElement(dom.Dialog).Behaviour())
	assert.Equal(t, dom.Choice, dom.NewElement(dom.Select).Behaviour())
	assert.Equal(t, dom.Offered, dom.NewElement(dom.Option).Behaviour())
	assert.Equal(t, dom.Disclosure, dom.NewElement(dom.Details).Behaviour())
	assert.Equal(t, dom.Discloser, dom.NewElement(dom.Summary).Behaviour())
	assert.Equal(t, dom.ShowsProgress, dom.NewElement(dom.Progress).Behaviour())
	assert.Equal(t, dom.ShowsPicture, dom.NewElement(dom.Img).Behaviour())
	assert.Equal(t, dom.NoBehaviour, dom.NewElement(dom.Div).Behaviour())
	assert.Equal(t, dom.NoBehaviour, dom.NewNamedElement("x-card").Behaviour())
	assert.Equal(t, dom.NoBehaviour, dom.NewText("press").Behaviour())
}

func TestAnInputsBehaviourIsItsTypes(t *testing.T) {
	types := map[string]dom.Behaviour{
		"button":   dom.Press,
		"submit":   dom.Press,
		"RESET":    dom.Press,
		"checkbox": dom.Check,
		"range":    dom.Range,
		"text":     dom.EditLine,
		"Password": dom.EditLine,
		"number":   dom.EditLine,
		"unheard":  dom.EditLine,
		"radio":    dom.NoBehaviour,
		"date":     dom.NoBehaviour,
		"image":    dom.NoBehaviour,
	}
	for typ, want := range types {
		n := dom.NewElement(dom.Input)
		n.SetAttr("type", typ)

		assert.Equal(t, want, n.Behaviour(), typ)
	}

	assert.Equal(t, dom.EditLine, dom.NewElement(dom.Input).Behaviour(), "no type is text")
}

func TestABehaviourGivenHoldsOverTheTags(t *testing.T) {
	n := dom.NewNamedElement("x-card")
	dom.SetBehaviour(n, dom.Press)

	assert.Equal(t, dom.Press, n.Behaviour())
	assert.Equal(t, "press", n.Behaviour().String())
	assert.Empty(t, dom.NoBehaviour.String())
}
