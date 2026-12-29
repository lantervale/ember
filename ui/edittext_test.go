package ui_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

const pageBox = "display: inline-block; box-sizing: border-box; width: 100px; height: 60px; padding: 0; border: 0; " +
	"overflow: auto; font: 16px Go; line-height: 20px"

func textArea(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{css.Style(pageBox)},
		args...,
	)

	return html.Textarea(given...)
}

// neutralPage is an element of no known tag given text to edit.
func neutralPage(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.EditText(),
			css.Style(pageBox),
		},
		args...,
	)

	return ui.Element("x-page", given...)
}

// onEachPage runs check on a textarea and on a neutral element given text
// to edit: what one does, the other does.
func onEachPage(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("textarea", func(t *testing.T) { check(t, textArea) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralPage) })
}

func TestEnterBreaksTheLineOfATextAndSubmitsNothing(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		submitted := 0
		n := build(ui.Text("one"), ui.OnSubmit(func() { submitted++ }))
		send := html.Button(ui.Text("Send"))
		l := liveDoc(t, html.Form(n, send))
		l.clickAt(n)
		require.True(t, l.doc.Focused(n))

		l.key(input.KeyEnter)
		l.typed("two")

		assert.Equal(t, "one\ntwo", l.doc.Value(n))
		assert.Zero(t, submitted)
		assert.Empty(t, l.clicks)
	})
}

func TestTheSubmitShortcutSubmitsAText(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		submitted := 0
		n := build(ui.Text("one"), ui.OnSubmit(func() { submitted++ }))
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)

		held := input.KeyLeftControl
		if runtime.GOOS == "darwin" {
			held = input.KeyLeftSuper
		}
		l.win.Input().SetKey(held, true)
		l.key(input.KeyEnter)
		l.win.Input().SetKey(held, false)
		l.frames(1)

		assert.Equal(t, 1, submitted)
		assert.Equal(t, "one", l.doc.Value(n))
	})
}

func TestUpAndDownMoveBetweenTheLinesOfAText(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		n := build(ui.Text("one\n\ntwo"))
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)
		l.key(input.KeyPageUp)
		l.key(input.KeyHome)

		l.key(input.KeyDown)
		l.typed("x")
		assert.Equal(t, "one\nx\ntwo", l.doc.Value(n), "the empty line holds the caret")

		l.key(input.KeyUp)
		l.key(input.KeyEnd)
		l.typed("y")
		assert.Equal(t, "oney\nx\ntwo", l.doc.Value(n))
	})
}

func TestATextTallerThanItsBoxScrollsToItsCaret(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		n := build()
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)

		for range 6 {
			l.typed("a line")
			l.key(input.KeyEnter)
		}
		l.frames(1)

		assert.Positive(t, l.doc.Scroll(n).Y)
		assert.InDelta(t, 60, l.doc.BorderBox(n).H, 0.01, "its text never makes it taller")
	})
}

func TestATextReadsATextareasAttributes(t *testing.T) {
	const sheet = ":placeholder-shown { width: 60px !important } :invalid { height: 30px !important }"
	onEachPage(t, func(t *testing.T, build liner) {
		n := build(ui.Placeholder("Notes"), ui.Attr("required", ""), ui.Attr("maxlength", "3"))
		fixed := build(ui.Attr("readonly", ""), ui.Text("kept"))
		off := build(ui.Disabled(), ui.Text("off"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n, fixed, off)
		assert.InDelta(t, 60, l.doc.BorderBox(n).W, 0.01, ":placeholder-shown")
		assert.InDelta(t, 30, l.doc.BorderBox(n).H, 0.01, ":invalid while a required text is empty")

		l.clickAt(n)
		l.typed("abcde")
		l.frames(1)
		assert.Equal(t, "abc", l.doc.Value(n))
		assert.InDelta(t, 100, l.doc.BorderBox(n).W, 0.01)
		assert.InDelta(t, 60, l.doc.BorderBox(n).H, 0.01)

		l.clickAt(fixed)
		l.typed("x")
		assert.Equal(t, "kept", l.doc.Value(fixed))

		l.clickAt(off)
		assert.False(t, l.doc.Focused(off))
	})
}

func TestATextIsSetByAutomationAndNamedByItsLabel(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		n := build(ui.ID("notes"), ui.Text("one"))
		words := html.Span(ui.Text("Notes"))
		l := liveDoc(t, html.Label(words, n))
		assert.Equal(t, []string{"Notes"}, l.roles(automation.RoleTextInput))

		l.auto.Queue(l.idEnding(t, "notes"), automation.ActSet, "one\ntwo")
		l.frames(2)
		assert.Equal(t, "one\ntwo", l.doc.Value(n))

		l.clickAt(words)
		assert.True(t, l.doc.Focused(n))
	})
}

func TestAClickOnItsLabelFocusesAText(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		inside := build()
		around := html.Span(ui.Text("Notes"))
		named := build(ui.ID("more"))
		naming := html.Label(ui.For("more"), ui.Text("More"))
		l := liveDoc(t, html.Label(around, inside), named, naming)

		l.clickAt(around)
		assert.True(t, l.doc.Focused(inside), "the one inside its label")

		l.clickAt(naming)
		assert.True(t, l.doc.Focused(named), "the one its label names")
	})
}

func TestADisabledFieldsetDisablesItsTexts(t *testing.T) {
	const sheet = ":disabled { color: rgb(255, 0, 0) !important }"
	onEachPage(t, func(t *testing.T, build liner) {
		n := build(ui.Text("kept"))
		set := html.Fieldset(ui.Attr("disabled", ""), n)
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, set)

		l.clickAt(n)
		l.typed("!")

		assert.False(t, l.doc.Focused(n))
		assert.Equal(t, "kept", l.doc.Value(n))
		assert.Equal(t, paintedRed, l.colorOf(t, n), "matched by :disabled")

		set.RemoveAttr("disabled")
		l.frames(2)
		l.clickAt(n)
		assert.True(t, l.doc.Focused(n), "enabled again")
	})
}

func TestADragSelectsATextsLinesAlone(t *testing.T) {
	onEachPage(t, func(t *testing.T, build liner) {
		n := build(ui.Text("one\ntwo"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(selectable)}, html.P(ui.Text("before")), n)

		l.drag(alongOf(n, 0, 0.1), alongOf(n, 0.9, 0.5))
		assert.Empty(t, l.doc.Selection().Text, "the page's selection leaves it out")

		l.typed("x")
		assert.Equal(t, "x", l.doc.Value(n))
	})
}

func TestATextIsAsBigAsATextareaUntilItsStyleSaysOtherwise(t *testing.T) {
	const plain = "font: 16px Go; line-height: 20px; padding: 0; border: 0; overflow: auto"
	sizes := map[string][]ui.Arg{
		"20 by 2":           {css.Style(plain)},
		"its rows and cols": {css.Style(plain), ui.Attr("rows", "5"), ui.Attr("cols", "8")},
	}
	for name, args := range sizes {
		t.Run(name, func(t *testing.T) {
			area := html.Textarea(args...)
			n := ui.Element("x-page", append([]ui.Arg{ui.EditText()}, args...)...)
			liveDoc(t, html.Div(area), html.Div(n))

			require.Positive(t, dom.BorderBoxOf(n).W)
			assert.InDelta(t, dom.BorderBoxOf(area).W, dom.BorderBoxOf(n).W, 0.01)
			assert.InDelta(t, dom.BorderBoxOf(area).H, dom.BorderBoxOf(n).H, 0.01)
		})
	}
}

func TestANeutralTextStartsWithItsValueElseTheTextInside(t *testing.T) {
	valued := neutralPage(ui.Value("value"), ui.Text("inside"))
	inside := neutralPage(ui.Text("inside"))
	area := textArea(ui.Value("value"), ui.Text("inside"))
	l := liveDoc(t, valued, inside, area)

	assert.Equal(t, "value", l.doc.Value(valued))
	assert.Equal(t, "inside", l.doc.Value(inside))
	assert.Equal(t, "inside", l.doc.Value(area), "a textarea has no value attribute")
}

func TestANeutralTextKeepsItsBreaksWhateverItsWhiteSpace(t *testing.T) {
	for _, space := range []string{"normal", "nowrap", "pre-wrap", "pre-line"} {
		t.Run(space, func(t *testing.T) {
			n := neutralPage(css.Style("white-space: "+space), ui.Text("a\nb\nc\nd\ne\nf"))
			l := liveDoc(t, n)
			l.doc.Focus(n)
			l.frames(1)
			l.key(input.KeyPageDown)
			l.key(input.KeyPageDown)
			l.frames(1)

			assert.Positive(t, l.doc.Scroll(n).Y, "six lines in the room of three")
		})
	}
}

func TestANeutralTextKeepsItsSpacesWhateverItsWhiteSpace(t *testing.T) {
	for _, space := range []string{"normal", "nowrap", "pre-wrap", "pre-line"} {
		t.Run(space, func(t *testing.T) {
			n := neutralPage(css.Style("white-space: "+space), ui.Text("a          b"))
			l := liveDoc(t, n)

			l.clickAt(n)
			l.key(input.KeyHome)
			l.drag(alongOf(n, 0.2, 0.1), alongOf(n, 0.35, 0.1))
			l.typed("-")

			assert.Regexp(t, "^a +- +b$", l.doc.Value(n), "a drag between the letters takes spaces alone")
		})
	}
}

func TestEditTextReadsBack(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(textArea()), ui.BehaviourOf(neutralPage()))
	assert.Equal(t, "edit-text", ui.BehaviourOf(neutralPage()).String())
}
