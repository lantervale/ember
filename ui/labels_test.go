package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// labeller builds an element that labels a control.
type labeller func(args ...ui.Arg) *ui.Node

// neutralLabeller is an element of no known tag given labels.
func neutralLabeller(args ...ui.Arg) *ui.Node {
	given := append([]ui.Arg{ui.Labels()}, args...)

	return ui.Element("x-label", given...)
}

// onEachLabeller runs check on a label and on a neutral element given
// labels: what one does, the other does.
func onEachLabeller(t *testing.T, check func(t *testing.T, build labeller)) {
	t.Helper()
	t.Run("label", func(t *testing.T) { check(t, html.Label) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralLabeller) })
}

func TestALabellersClickWorksTheControlItNames(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		name := html.Input(ui.ID("name"))
		naming := build(ui.For("name"), ui.Text("Name"))
		send := html.Button(ui.ID("send"), ui.Text("Send"))
		sending := build(ui.For("send"), ui.Text("Sends the form"))
		l := liveDoc(t, naming, name, sending, send)

		l.clickAt(naming)
		assert.True(t, l.doc.Focused(name))

		l.clickAt(sending)
		assert.True(t, l.doc.Focused(send))
		assert.Equal(t, []*ui.Node{send}, l.clicks, "the control's click, not its own")
	})
}

func TestALabellerWorksTheFirstControlInIt(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		words := html.Span(ui.Text("Torch"))
		first := neutralChecker()
		second := neutralChecker()
		l := liveDoc(t, build(words, first, second))

		l.clickAt(words)
		assert.True(t, l.doc.Checked(first))
		assert.False(t, l.doc.Checked(second))

		l.clickAt(first)
		assert.False(t, l.doc.Checked(first), "a click on the control itself works it once")
	})
}

func TestALabellerNamesItsControlToAutomation(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		held := checkbox()
		named := checkbox(ui.ID("lamp"))
		l := liveDoc(t,
			build(ui.Text("Torch"), held),
			build(ui.For("lamp"), ui.Text("Lamp")),
			named,
		)

		assert.Equal(t, []string{"Torch", "Lamp"}, l.roles(automation.RoleToggle))

		l.act(t, "torch", automation.ActPress)
		assert.True(t, l.doc.Checked(held))
	})
}

func TestALabellerOfADisabledControlDoesNothing(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		off := checkbox(ui.Disabled())
		words := html.Span(ui.Text("Torch"))
		l := liveDoc(t, build(words, off))

		l.clickAt(words)

		assert.False(t, l.doc.Checked(off))
		assert.False(t, l.doc.Focused(off))
	})
}

func TestADragFromALabellerSelectsNoText(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		naming := build(ui.Text("one two three"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(selectable)}, naming, html.P(ui.Text("after")))

		l.drag(alongOf(naming, 0.1, 0.5), alongOf(naming, 0.9, 0.5))

		assert.Empty(t, l.doc.Selection().Text)
	})
}

func TestALabellerNamingALabellerNamesNothing(t *testing.T) {
	onEachLabeller(t, func(t *testing.T, build labeller) {
		first := build(ui.ID("first"), ui.For("second"), ui.Text("First"))
		second := build(ui.ID("second"), ui.For("first"), ui.Text("Second"))
		l := liveDoc(t, first, second)

		l.clickAt(first)

		assert.Empty(t, l.clicks)
	})
}

func TestALabelGivenAnotherBehaviourLabelsNothing(t *testing.T) {
	inner := checkbox()
	words := html.Span(ui.Text("Torch"))
	pressing := html.Label(ui.Press(), words, inner)
	l := liveDoc(t, pressing)

	l.clickAt(words)

	assert.Equal(t, []*ui.Node{pressing}, l.clicks)
	assert.False(t, l.doc.Checked(inner))
}

func TestLabelsReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Label()), ui.BehaviourOf(neutralLabeller()))
	assert.Equal(t, "label", ui.BehaviourOf(neutralLabeller()).String())

	plain := ui.Element("x-plain", ui.Text("Torch"))
	labelling := neutralLabeller(ui.Text("Torch"))
	liveDoc(t, html.Div(plain), html.Div(labelling))
	assert.Equal(t, dom.BorderBoxOf(plain).W, dom.BorderBoxOf(labelling).W)
	assert.Equal(t, dom.BorderBoxOf(plain).H, dom.BorderBoxOf(labelling).H)
}
