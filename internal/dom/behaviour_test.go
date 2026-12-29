package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestATagAsksForItsBehaviour(t *testing.T) {
	assert.Equal(t, dom.Press, dom.BehaviourOf(dom.NewElement(dom.Button)))
	assert.Equal(t, dom.Labels, dom.BehaviourOf(dom.NewElement(dom.Label)))
	assert.Equal(t, dom.EditText, dom.BehaviourOf(dom.NewElement(dom.Textarea)))
	assert.Equal(t, dom.OpensModal, dom.BehaviourOf(dom.NewElement(dom.Dialog)))
	assert.Equal(t, dom.Choice, dom.BehaviourOf(dom.NewElement(dom.Select)))
	assert.Equal(t, dom.Offered, dom.BehaviourOf(dom.NewElement(dom.Option)))
	assert.Equal(t, dom.Disclosure, dom.BehaviourOf(dom.NewElement(dom.Details)))
	assert.Equal(t, dom.Discloser, dom.BehaviourOf(dom.NewElement(dom.Summary)))
	assert.Equal(t, dom.ShowsProgress, dom.BehaviourOf(dom.NewElement(dom.Progress)))
	assert.Equal(t, dom.ShowsPicture, dom.BehaviourOf(dom.NewElement(dom.Img)))
	assert.Equal(t, dom.NoBehaviour, dom.BehaviourOf(dom.NewElement(dom.Div)))
	assert.Equal(t, dom.NoBehaviour, dom.BehaviourOf(dom.NewNamedElement("x-card")))
	assert.Equal(t, dom.NoBehaviour, dom.BehaviourOf(dom.NewText("press")))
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

		assert.Equal(t, want, dom.BehaviourOf(n), typ)
	}

	assert.Equal(t, dom.EditLine, dom.BehaviourOf(dom.NewElement(dom.Input)), "no type is text")
}

func TestABehaviourGivenHoldsOverTheTags(t *testing.T) {
	n := dom.NewNamedElement("x-card")
	dom.SetBehaviour(n, dom.Press)

	assert.Equal(t, dom.Press, dom.BehaviourOf(n))
	assert.Equal(t, "press", dom.BehaviourOf(n).String())
	assert.Empty(t, dom.NoBehaviour.String())
}
