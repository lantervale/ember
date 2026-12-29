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

// checker builds an element that is checked and unchecked.
type checker func(args ...ui.Arg) *ui.Node

func checkbox(args ...ui.Arg) *ui.Node {
	given := append([]ui.Arg{ui.Type("checkbox")}, args...)

	return html.Input(given...)
}

func switchBox(args ...ui.Arg) *ui.Node {
	given := append([]ui.Arg{ui.Attr("switch", "")}, args...)

	return checkbox(given...)
}

// neutralChecker is an element of no known tag given check, of a size of
// its own.
func neutralChecker(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Check(),
			css.Style("display: inline-block; width: 20px; height: 20px"),
		},
		args...,
	)

	return ui.Element("x-check", given...)
}

// onEachChecker runs check on a checkbox, on a switch and on a neutral
// element given check: what one does, the others do.
func onEachChecker(t *testing.T, check func(t *testing.T, build checker)) {
	t.Helper()
	t.Run("checkbox", func(t *testing.T) { check(t, checkbox) })
	t.Run("switch", func(t *testing.T) { check(t, switchBox) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralChecker) })
}

func TestCheckTogglesByThePointerTheKeysAndAutomation(t *testing.T) {
	onEachChecker(t, func(t *testing.T, build checker) {
		edited, changed := 0, 0
		n := build(
			ui.ID("torch"),
			ui.Attr("aria-label", "Torch"),
			ui.OnInput(func() { edited++ }),
			ui.OnChange(func() { changed++ }),
		)
		l := liveDoc(t, n)
		assert.False(t, l.doc.Checked(n))
		assert.Empty(t, l.doc.Value(n))

		l.clickAt(n)
		assert.True(t, l.doc.Checked(n), "a click")
		assert.True(t, l.doc.Focused(n), "a click focuses it")
		assert.Equal(t, "on", l.doc.Value(n))

		l.key(input.KeySpace)
		assert.False(t, l.doc.Checked(n), "Space")

		assert.Len(t, l.roles(automation.RoleToggle), 1)
		l.act(t, "torch", automation.ActPress)
		assert.True(t, l.doc.Checked(n), "automation's press")

		assert.Equal(t, 3, edited)
		assert.Equal(t, 3, changed)
		assert.Empty(t, l.clicks, "it changes, it is not Clicked")
	})
}

func TestCheckStartsCheckedAndIsSetByTheProgram(t *testing.T) {
	sheet := css.CSS(`
.c { color: #00f; }
.c:checked { color: #0f0; }
.c:indeterminate { color: #f00; }
`)
	onEachChecker(t, func(t *testing.T, build checker) {
		n := build(ui.Class("c"), ui.Checked(true))
		l := liveDocWith(t, []ui.DocumentOption{sheet}, n)
		assert.True(t, l.doc.Checked(n))
		assert.Equal(t, paintedGreen, l.colorOf(t, n))

		l.doc.SetChecked(n, false)
		l.frames(1)
		assert.Equal(t, paintedBlue, l.colorOf(t, n))

		l.doc.SetIndeterminate(n, true)
		l.frames(1)
		assert.Equal(t, paintedRed, l.colorOf(t, n))

		l.clickAt(n)
		assert.False(t, l.doc.Indeterminate(n), "a click settles it")
		assert.True(t, l.doc.Checked(n))
	})
}

// TestACheckThatShowsNeitherIsNotChecked has the program tick it first: it stays ticked, and
// :checked leaves it out until it shows so again, as in Chrome.
func TestACheckThatShowsNeitherIsNotChecked(t *testing.T) {
	sheet := css.CSS(`
.c { color: #00f; }
.c:checked { color: #0f0; }
`)
	onEachChecker(t, func(t *testing.T, build checker) {
		n := build(ui.Class("c"), ui.Checked(true))
		l := liveDocWith(t, []ui.DocumentOption{sheet}, n)

		l.doc.SetIndeterminate(n, true)
		l.frames(1)
		assert.True(t, l.doc.Checked(n))
		assert.Equal(t, paintedBlue, l.colorOf(t, n))

		l.doc.SetIndeterminate(n, false)
		l.frames(1)
		assert.Equal(t, paintedGreen, l.colorOf(t, n))
	})
}

func TestCheckTakesItsPlaceInTheTabOrder(t *testing.T) {
	onEachChecker(t, func(t *testing.T, build checker) {
		before := html.Button(ui.Text("before"))
		n := build()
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

func TestADisabledCheckKeepsItsState(t *testing.T) {
	sheet := css.CSS(".c { color: #00f } .c:disabled { color: #f00 }")
	onEachChecker(t, func(t *testing.T, build checker) {
		off := build(ui.Class("c"), ui.Disabled())
		fenced := build(ui.Class("c"), ui.Checked(true))
		set := html.Fieldset(ui.Attr("disabled", ""), fenced)
		l := liveDocWith(t, []ui.DocumentOption{sheet}, off, set)

		l.clickAt(off)
		l.clickAt(fenced)

		assert.False(t, l.doc.Checked(off))
		assert.True(t, l.doc.Checked(fenced), "a disabled fieldset's")
		assert.False(t, l.doc.Focused(off))
		assert.Equal(t, paintedRed, l.colorOf(t, off))
		assert.Equal(t, paintedRed, l.colorOf(t, fenced))
	})
}

func TestALabelChecksWhatItHoldsOrNames(t *testing.T) {
	onEachChecker(t, func(t *testing.T, build checker) {
		held := build()
		words := html.Span(ui.Text("Torch"))
		named := build(ui.ID("lamp"))
		naming := html.Label(ui.For("lamp"), ui.Text("Lamp"))
		l := liveDoc(t, html.Label(words, held), named, naming)

		l.clickAt(words)
		l.clickAt(naming)

		assert.True(t, l.doc.Checked(held))
		assert.True(t, l.doc.Checked(named))
		assert.ElementsMatch(t, []string{"Torch", "Lamp"}, l.roles(automation.RoleToggle))
	})
}

func TestARequiredCheckHoldsItsFormUntilChecked(t *testing.T) {
	onEachChecker(t, func(t *testing.T, build checker) {
		agree := build(ui.Attr("required", ""))
		send := html.Button(ui.Text("Send"))
		form := html.Form(agree, send)
		l := liveDoc(t, form)
		assert.False(t, l.doc.Valid(agree))

		l.clickAt(send)
		assert.Empty(t, l.submitted())
		assert.True(t, l.doc.Focused(agree), "the first invalid control takes the focus")

		l.clickAt(agree)
		l.clickAt(send)
		assert.Equal(t, []*ui.Node{form}, l.submitted())
	})
}

func TestACheckIsNamedByItsOwnTextWithoutALabel(t *testing.T) {
	n := ui.Element("x-check", ui.Check(), ui.Text("Torch"))
	l := liveDoc(t, n)

	assert.Equal(t, []string{"Torch"}, l.roles(automation.RoleToggle))
}

func TestAButtonGivenCheckSubmitsNoForm(t *testing.T) {
	name := html.Input()
	other := html.Input()
	toggle := html.Button(ui.Text("Torch"), ui.Check())
	l := liveDoc(t, html.Form(name, other, toggle))

	l.clickAt(toggle)
	assert.True(t, l.doc.Checked(toggle))

	l.clickAt(name)
	l.typed("a")
	l.key(input.KeyEnter)
	assert.True(t, l.doc.Checked(toggle), "it is no default button")
	assert.Equal(t, []*ui.Node{name}, l.submitted(), "the field's own alone")
}

func TestCheckReadsBackAndTheLastBehaviourHolds(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(checkbox()), ui.BehaviourOf(neutralChecker()))
	assert.Equal(t, "check", ui.BehaviourOf(neutralChecker()).String())

	pressing := checkbox(ui.Press(), css.Style("width: 20px; height: 20px"))
	l := liveDoc(t, pressing)
	l.clickAt(pressing)
	assert.Equal(t, []*ui.Node{pressing}, l.clicks)
	assert.False(t, l.doc.Checked(pressing))
}

func TestCheckGivesNoLook(t *testing.T) {
	plain := ui.Element("x-plain", ui.Text("Torch"))
	checked := ui.Element("x-check", ui.Check(), ui.Checked(true), ui.Text("Torch"))
	liveDoc(t, html.Div(plain), html.Div(checked))

	assert.Equal(t, dom.BorderBoxOf(plain).W, dom.BorderBoxOf(checked).W)
	assert.Equal(t, dom.BorderBoxOf(plain).H, dom.BorderBoxOf(checked).H)
}

func TestALabelledChecksPathIsItsLabelsNotItsOwnText(t *testing.T) {
	n := ui.Element("x-check", ui.Check(), ui.Text("lit"))
	words := html.Span(ui.Text("Torch"))
	l := liveDoc(t, html.Label(words, n))

	l.act(t, "torch", automation.ActPress)

	assert.True(t, l.doc.Checked(n))
}
