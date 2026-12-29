package ui_test

import (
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

// liner builds an element that holds a line of text the user edits.
type liner func(args ...ui.Arg) *ui.Node

const lineBox = "display: inline-block; box-sizing: border-box; width: 100px; height: 20px; padding: 0; border: 0; " +
	"overflow: hidden"

func textInput(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{css.Style(lineBox)},
		args...,
	)

	return html.Input(given...)
}

// neutralLiner is an element of no known tag given a line to edit.
func neutralLiner(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.EditLine(),
			css.Style(lineBox),
		},
		args...,
	)

	return ui.Element("x-line", given...)
}

// onEachLiner runs check on a text input and on a neutral element given a
// line to edit: what one does, the other does.
func onEachLiner(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("input", func(t *testing.T) { check(t, textInput) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralLiner) })
}

func TestALineIsTypedInOnceClicked(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		edited, changed := 0, 0
		n := build(
			ui.Value("ab"),
			ui.OnInput(func() { edited++ }),
			ui.OnChange(func() { changed++ }),
		)
		next := html.Button(ui.Text("next"))
		l := liveDoc(t, n, next)

		l.clickAt(n)
		require.True(t, l.doc.Focused(n))

		l.typed("cd")
		assert.Equal(t, "abcd", l.doc.Value(n), "a click past the text puts the caret at its end")
		assert.Positive(t, edited)
		assert.Zero(t, changed, "not left yet")

		l.key(input.KeyBackspace)
		assert.Equal(t, "abc", l.doc.Value(n))

		l.key(input.KeyHome)
		l.typed("_")
		assert.Equal(t, "_abc", l.doc.Value(n))

		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(next))
		assert.Equal(t, 1, changed, "left")
	})
}

func TestALinesTextIsSelectedByADoubleClickAndReplaced(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.Value("lantern"))
		l := liveDoc(t, n)
		l.clickAt(n)
		l.clickAt(n)

		l.typed("x")

		assert.Equal(t, "x", l.doc.Value(n))
	})
}

func TestADragSelectsALinesTextAlone(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.Value("one"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(selectable)}, html.P(ui.Text("before")), n)

		l.drag(alongOf(n, 0, 0.5), alongOf(n, 0.9, 0.5))
		assert.Empty(t, l.doc.Selection().Text, "the page's selection leaves it out")

		l.typed("x")
		assert.Equal(t, "x", l.doc.Value(n))
	})
}

func TestALineReadsAnInputsLimits(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		short := build(ui.Attr("maxlength", "3"))
		fixed := build(ui.Attr("readonly", ""), ui.Value("kept"))
		off := build(ui.Disabled(), ui.Value("off"))
		l := liveDoc(t, short, fixed, off)

		l.clickAt(short)
		l.typed("abcde")
		assert.Equal(t, "abc", l.doc.Value(short))

		l.clickAt(fixed)
		l.typed("x")
		assert.True(t, l.doc.Focused(fixed))
		assert.Equal(t, "kept", l.doc.Value(fixed))

		l.clickAt(off)
		assert.False(t, l.doc.Focused(off))
	})
}

func TestAnEmptyLineShowsItsPlaceholder(t *testing.T) {
	const sheet = ":placeholder-shown { width: 60px !important } :invalid { height: 30px !important }"
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.Placeholder("Name"), ui.Attr("required", ""))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
		assert.InDelta(t, 60, l.doc.BorderBox(n).W, 0.01, ":placeholder-shown")
		assert.InDelta(t, 30, l.doc.BorderBox(n).H, 0.01, ":invalid while a required line is empty")

		l.doc.Focus(n)
		l.frames(1)
		l.typed("Ada")
		l.frames(1)
		assert.InDelta(t, 100, l.doc.BorderBox(n).W, 0.01)
		assert.InDelta(t, 20, l.doc.BorderBox(n).H, 0.01)
	})
}

func TestALineOfAPatternIsInvalidUntilItMatches(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("pattern", "[0-9]+"), ui.Value("a"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(":invalid { width: 60px !important }")}, n)
		assert.InDelta(t, 60, l.doc.BorderBox(n).W, 0.01)

		l.doc.SetValue(n, "12")
		l.frames(1)
		assert.InDelta(t, 100, l.doc.BorderBox(n).W, 0.01)
	})
}

func TestEnterInALineSubmitsItsForm(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		submitted := 0
		n := build(ui.OnSubmit(func() { submitted++ }))
		pressed := 0
		send := html.Button(ui.Text("Send"), ui.OnClick(func() { pressed++ }))
		l := liveDoc(t, html.Form(n, send))
		l.doc.Focus(n)
		l.frames(1)

		l.key(input.KeyEnter)

		assert.Equal(t, 1, submitted)
		assert.Equal(t, 1, pressed, "its form's button")
	})
}

func TestALineIsSetByAutomationAndNamedByItsLabel(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.ID("name"), ui.Placeholder("Who"))
		words := html.Span(ui.Text("Name"))
		l := liveDoc(t, html.Label(words, n))
		assert.Equal(t, []string{"Name"}, l.roles(automation.RoleTextInput))

		l.auto.Queue(l.idEnding(t, "name"), automation.ActSet, "Ada")
		l.frames(2)
		assert.Equal(t, "Ada", l.doc.Value(n))

		l.clickAt(words)
		assert.True(t, l.doc.Focused(n))
	})
}

func TestAPasswordLineNeverShowsWhatItHolds(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.ID("secret"), ui.Type("password"), ui.Value("abc"))
		l := liveDoc(t, n)

		_, all := l.auto.Snapshot("", "")
		for _, e := range all {
			assert.NotEqual(t, "abc", e.Value)
		}
		assert.Equal(t, "abc", l.doc.Value(n))
	})
}

func TestALineScrollsToItsCaret(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build()
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)

		l.typed("a line much longer than its box is wide")
		l.frames(1)
		assert.Positive(t, l.doc.Scroll(n).X)
		assert.InDelta(t, 100, l.doc.BorderBox(n).W, 0.01, "its text never widens it")

		l.key(input.KeyHome)
		l.frames(1)
		assert.Zero(t, l.doc.Scroll(n).X)
	})
}

func TestANeutralLineStandsWholeInAnySituation(t *testing.T) {
	cases := map[string]string{
		"inline": "",
		"block":  "display: block",
		"flex":   "display: flex",
	}
	for name, style := range cases {
		t.Run(name, func(t *testing.T) {
			n := ui.Element("x-line", ui.EditLine(), css.Style(style))
			l := liveDoc(t, html.Div(ui.Text("Name "), n))
			require.Positive(t, l.doc.BorderBox(n).W)
			require.Positive(t, l.doc.BorderBox(n).H, "a line high while it is empty")
			empty := l.doc.BorderBox(n)

			l.clickAt(n)
			l.typed("Ada")
			l.frames(1)

			assert.Equal(t, "Ada", l.doc.Value(n))
			assert.Equal(t, empty, l.doc.BorderBox(n))
		})
	}
}

func TestALineIsAsWideAsAnInputUntilItsStyleSaysOtherwise(t *testing.T) {
	const plain = "font: 16px Go; padding: 0; border: 0"
	sizes := map[string][]ui.Arg{
		"20 characters": {css.Style(plain)},
		"its size":      {css.Style(plain), ui.Attr("size", "8")},
	}
	for name, args := range sizes {
		t.Run(name, func(t *testing.T) {
			in := html.Input(args...)
			n := ui.Element("x-line", append([]ui.Arg{ui.EditLine()}, args...)...)
			liveDoc(t, html.Div(in), html.Div(n))

			require.Positive(t, dom.BorderBoxOf(n).W)
			assert.InDelta(t, dom.BorderBoxOf(in).W, dom.BorderBoxOf(n).W, 0.01)
		})
	}
}

func TestADisabledFieldsetDisablesItsLines(t *testing.T) {
	onEachLiner(t, func(t *testing.T, build liner) {
		n := build(ui.Value("kept"))
		l := liveDoc(t, html.Fieldset(ui.Attr("disabled", ""), n))

		l.clickAt(n)

		assert.False(t, l.doc.Focused(n))
	})
}

func TestABlockLineFillsItsContainer(t *testing.T) {
	n := ui.Element("x-line", ui.EditLine(), css.Style("display: block"))
	liveDoc(t, html.Div(css.Style("width: 300px"), n))

	assert.InDelta(t, 300, dom.BorderBoxOf(n).W, 0.01)
}

func TestALineShowsItsValueAndNotItsChildren(t *testing.T) {
	inside := html.Span(ui.Text("inside"))
	n := neutralLiner(ui.Value("value"), inside)
	l := liveDoc(t, n)

	assert.Zero(t, l.doc.BorderBox(inside))
	assert.Equal(t, "value", l.doc.Value(n))
}

func TestEditLineReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(textInput()), ui.BehaviourOf(neutralLiner()))
	assert.Equal(t, "edit-line", ui.BehaviourOf(neutralLiner()).String())

	const block = "display: block; width: 100px"
	plain := ui.Element("x-plain", css.Style(block), ui.Text("Ada"))
	line := ui.Element("x-line", ui.EditLine(), css.Style(block), ui.Value("Ada"))
	liveDoc(t, plain, line)
	assert.Equal(t, dom.BorderBoxOf(plain).W, dom.BorderBoxOf(line).W)
	assert.Equal(t, dom.BorderBoxOf(plain).H, dom.BorderBoxOf(line).H)
}
