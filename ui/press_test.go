package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// presser builds an element that presses.
type presser func(args ...ui.Arg) *ui.Node

// neutralPresser is an element of no known tag given press.
func neutralPresser(args ...ui.Arg) *ui.Node {
	given := append([]ui.Arg{ui.Press()}, args...)

	return ui.Element("x-press", given...)
}

// onEachPresser runs check on a button and on a neutral element given
// press: what one does, the other does.
func onEachPresser(t *testing.T, check func(t *testing.T, press presser)) {
	t.Helper()
	t.Run("button", func(t *testing.T) { check(t, html.Button) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralPresser) })
}

func TestPressClicksByThePointerTheKeysAndAutomation(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		called := 0
		n := press(ui.ID("go"), ui.Text("Go"), ui.OnClick(func() { called++ }))
		l := liveDoc(t, n)

		l.clickAt(n)
		assert.Equal(t, []*ui.Node{n}, l.clicks, "a click")
		assert.True(t, l.doc.Focused(n), "a click focuses it")

		l.key(input.KeyEnter)
		l.key(input.KeySpace)
		assert.Len(t, l.clicks, 3, "Enter and Space")

		assert.Equal(t, []string{"Go"}, l.roles(automation.RoleButton))
		l.act(t, "go", automation.ActPress)
		assert.Len(t, l.clicks, 4, "automation's press")
		assert.Equal(t, 4, called)
	})
}

func TestPressTakesItsPlaceInTheTabOrder(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		before := html.Button(ui.Text("before"))
		n := press(ui.Text("Go"))
		after := html.Button(ui.Text("after"))
		l := liveDoc(t, before, n, after)
		l.doc.Focus(before)
		l.frames(1)

		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(n))

		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(after))
	})
}

func TestADisabledPressTakesNoClickAndNoFocus(t *testing.T) {
	sheet := css.CSS(".p { color: #00f } .p:disabled { color: #f00 }")
	onEachPresser(t, func(t *testing.T, press presser) {
		off := press(ui.Class("p"), ui.Text("off"), ui.Disabled())
		on := press(ui.Class("p"), ui.Text("on"))
		fenced := press(ui.Class("p"), ui.Text("fenced"))
		set := html.Fieldset(ui.Attr("disabled", ""), fenced)
		l := liveDocWith(t, []ui.DocumentOption{sheet}, off, on, set)

		l.clickAt(off)
		l.clickAt(fenced)
		assert.Empty(t, l.clicks)
		assert.False(t, l.doc.Focused(off))
		assert.False(t, l.doc.Focused(fenced))

		assert.Equal(t, paintedRed, l.colorOf(t, off))
		assert.Equal(t, paintedRed, l.colorOf(t, fenced), "a disabled fieldset's")
		assert.Equal(t, paintedBlue, l.colorOf(t, on))
	})
}

func TestPressIsStyledByItsStates(t *testing.T) {
	sheet := css.CSS(".p { color: #00f } .p:hover { color: #0f0 } .p:active { color: #f00 }")
	onEachPresser(t, func(t *testing.T, press presser) {
		n := press(ui.Class("p"), ui.Text("Go"))
		l := liveDocWith(t, []ui.DocumentOption{sheet}, n)
		assert.Equal(t, paintedBlue, l.colorOf(t, n))

		in := l.win.Input()
		in.SetMouse(l.doc.BorderBox(n).Center())
		l.frames(2)
		assert.Equal(t, paintedGreen, l.colorOf(t, n))

		in.SetMouseButton(input.MouseLeft, true)
		l.frames(2)
		assert.Equal(t, paintedRed, l.colorOf(t, n))
	})
}

func TestALabelPressesWhatItHolds(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		n := press(ui.Text("Go"))
		words := html.Span(ui.Text("the label's own words"))
		l := liveDoc(t, html.Label(words, n))

		l.clickAt(words)

		assert.Contains(t, l.clicks, n)
		assert.True(t, l.doc.Focused(n))
	})
}

func TestAPressOfTypeSubmitSubmitsItsForm(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		name := html.Input()
		plain := press(ui.Type("button"), ui.Text("Plain"))
		send := press(ui.Type("submit"), ui.Text("Send"))
		form := html.Form(name, plain, send)
		l := liveDoc(t, form)

		l.clickAt(plain)
		assert.Empty(t, l.submitted())

		l.clickAt(send)
		assert.Equal(t, []*ui.Node{form}, l.submitted())

		l.clickAt(name)
		l.typed("a")
		l.key(input.KeyEnter)
		assert.Equal(t, send, l.clicks[len(l.clicks)-1], "Enter in a field presses it")
	})
}

func TestOnlyAButtonSubmitsWithoutAType(t *testing.T) {
	button := html.Button(ui.Text("Send"))
	neutral := neutralPresser(ui.Text("Not"))
	first := html.Form(button)
	second := html.Form(neutral)
	l := liveDoc(t, first, second)

	l.clickAt(neutral)
	assert.Empty(t, l.submitted())

	l.clickAt(button)
	assert.Equal(t, []*ui.Node{first}, l.submitted())
}

func TestAPressOfTypeResetEmptiesItsField(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		field := html.Input(ui.ID("q"), ui.Value("crypt"))
		reset := press(ui.Type("reset"), ui.Attr("aria-controls", "q"), ui.Text("clear"))
		l := liveDoc(t, field, reset)

		l.clickAt(reset)

		assert.Empty(t, l.doc.Value(field))
	})
}

func TestPressClosesItsDialogWithItsValueAndTogglesItsPopover(t *testing.T) {
	onEachPresser(t, func(t *testing.T, press presser) {
		save := press(ui.Text("Save"), ui.Attr("formmethod", "dialog"), ui.Value("save"))
		dialog := html.Dialog(save)
		open := press(ui.Text("More"), ui.Attr("popovertarget", "more"))
		more := html.Div(ui.ID("more"), ui.Attr("popover", ""), ui.Text("more"))
		l := liveDoc(t, open, more, dialog)
		assert.Equal(t, "save", l.doc.Value(save))

		l.clickAt(open)
		assert.Positive(t, l.doc.BorderBox(more).W)

		l.doc.ShowModal(dialog)
		l.frames(2)
		l.clickAt(save)
		assert.Equal(t, []ui.Closed{{Node: dialog, Value: "save"}}, l.closed)
	})
}

func TestPressReadsBack(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Button()), ui.BehaviourOf(neutralPresser()))
	assert.Equal(t, "press", ui.BehaviourOf(neutralPresser()).String())
	assert.NotEqual(t, ui.BehaviourOf(html.Button()), ui.BehaviourOf(ui.Element("x-press")))
}

func TestPressGivesNoLook(t *testing.T) {
	plain := ui.Element("x-plain", ui.Text("Go"))
	pressed := neutralPresser(ui.Text("Go"))
	liveDoc(t, html.Div(plain), html.Div(pressed))

	assert.Equal(t, dom.BorderBoxOf(plain).W, dom.BorderBoxOf(pressed).W)
	assert.Equal(t, dom.BorderBoxOf(plain).H, dom.BorderBoxOf(pressed).H)
}

func TestPressGivenToAnElementShownPressesFromThen(t *testing.T) {
	n := ui.Element("x-press", ui.Text("Go"))
	l := liveDoc(t, n)
	l.clickAt(n)
	assert.Empty(t, l.clicks)

	ui.Press().Apply(n)
	l.frames(1)
	l.clickAt(n)
	assert.Equal(t, []*ui.Node{n}, l.clicks)
}
