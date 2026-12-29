package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// ranger builds an element that holds a number between two bounds.
type ranger func(args ...ui.Arg) *ui.Node

const rangeBox = "display: inline-block; width: 100px; height: 20px"

func slider(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Type("range"),
			css.Style(rangeBox),
		},
		args...,
	)

	return html.Input(given...)
}

// neutralRanger is an element of no known tag given range.
func neutralRanger(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Range(),
			css.Style(rangeBox),
		},
		args...,
	)

	return ui.Element("x-range", given...)
}

// onEachRanger runs check on a range input and on a neutral element given
// range: what one does, the other does.
func onEachRanger(t *testing.T, check func(t *testing.T, build ranger)) {
	t.Helper()
	t.Run("input", func(t *testing.T) { check(t, slider) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralRanger) })
}

// alongOf is the point of n's box at the fractions x and y of its size.
func alongOf(n *ui.Node, x, y float32) geom.Vec2 {
	b := dom.BorderBoxOf(n)

	return geom.V2(b.X+x*b.W, b.Y+y*b.H)
}

func TestRangeFollowsThePointerAlongItsBox(t *testing.T) {
	onEachRanger(t, func(t *testing.T, build ranger) {
		edited, changed := 0, 0
		n := build(
			ui.OnInput(func() { edited++ }),
			ui.OnChange(func() { changed++ }),
		)
		l := liveDoc(t, n)
		assert.Equal(t, "50", l.doc.Value(n), "in the middle without a value")

		in := l.win.Input()
		in.SetMouse(alongOf(n, 0.25, 0.5))
		l.frames(1)
		in.SetMouseButton(input.MouseLeft, true)
		l.frames(1)
		assert.Equal(t, "25", l.doc.Value(n), "a press")
		assert.True(t, l.doc.Focused(n), "a press focuses it")
		assert.Equal(t, 0, changed, "not let go yet")

		in.SetMouse(alongOf(n, 0.8, 3))
		l.frames(1)
		assert.Equal(t, "80", l.doc.Value(n), "a drag, off its box too")

		in.SetMouse(alongOf(n, 4, 0.5))
		l.frames(1)
		assert.Equal(t, "100", l.doc.Value(n), "held to its end")

		in.SetMouseButton(input.MouseLeft, false)
		l.frames(2)
		assert.Equal(t, 3, edited)
		assert.Equal(t, 1, changed, "let go")
		assert.Empty(t, l.clicks)
	})
}

func TestRangeIsSteppedByTheKeysWithinItsBounds(t *testing.T) {
	onEachRanger(t, func(t *testing.T, build ranger) {
		n := build(
			ui.Attr("min", "10"),
			ui.Attr("max", "20"),
			ui.Attr("step", "2"),
			ui.Value("14"),
		)
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)
		assert.Equal(t, "14", l.doc.Value(n))

		l.key(input.KeyRight)
		assert.Equal(t, "16", l.doc.Value(n))

		l.key(input.KeyLeft)
		l.key(input.KeyLeft)
		assert.Equal(t, "12", l.doc.Value(n))

		l.key(input.KeyEnd)
		l.key(input.KeyRight)
		assert.Equal(t, "20", l.doc.Value(n))

		l.key(input.KeyHome)
		assert.Equal(t, "10", l.doc.Value(n))
	})
}

func TestRangeRunsAsItsTextDoes(t *testing.T) {
	flows := []struct {
		name  string
		style string
		at    geom.Vec2
	}{
		{"right to left", "direction: rtl", geom.V2(0.3, 0.5)},
		{"down", "writing-mode: vertical-lr; width: 20px; height: 100px", geom.V2(0.5, 0.7)},
		{"up", "writing-mode: vertical-lr; direction: rtl; width: 20px; height: 100px", geom.V2(0.5, 0.3)},
	}
	for _, flow := range flows {
		t.Run(flow.name, func(t *testing.T) {
			onEachRanger(t, func(t *testing.T, build ranger) {
				n := build(css.Style(flow.style))
				l := liveDoc(t, n)
				in := l.win.Input()

				in.SetMouse(alongOf(n, flow.at.X, flow.at.Y))
				l.frames(1)
				in.SetMouseButton(input.MouseLeft, true)
				l.frames(1)
				in.SetMouseButton(input.MouseLeft, false)
				l.frames(2)

				assert.Equal(t, "70", l.doc.Value(n))
			})
		})
	}
}

func TestADisabledRangeKeepsItsValue(t *testing.T) {
	onEachRanger(t, func(t *testing.T, build ranger) {
		off := build(ui.Disabled(), ui.Value("10"))
		fenced := build(ui.Value("20"))
		set := html.Fieldset(ui.Attr("disabled", ""), fenced)
		l := liveDoc(t, off, set)

		l.clickAt(off)
		l.clickAt(fenced)

		assert.Equal(t, "10", l.doc.Value(off))
		assert.Equal(t, "20", l.doc.Value(fenced), "a disabled fieldset's")
		assert.False(t, l.doc.Focused(off))
		assert.False(t, l.doc.Focused(fenced))
	})
}

func TestRangeIsSetByAutomationAndTheProgram(t *testing.T) {
	onEachRanger(t, func(t *testing.T, build ranger) {
		n := build(ui.ID("volume"))
		words := html.Span(ui.Text("Volume"))
		l := liveDoc(t, html.Label(words, n))
		assert.Equal(t, []string{"Volume"}, l.roles(automation.RoleSlider))

		l.auto.Queue(l.idEnding(t, "volume"), automation.ActSet, 40.0)
		l.frames(2)
		assert.Equal(t, "40", l.doc.Value(n))
		assert.Equal(t, []*ui.Node{n}, l.changes)

		l.doc.SetValue(n, "60")
		l.frames(1)
		assert.Equal(t, "60", l.doc.Value(n))
		assert.Len(t, l.changes, 1, "the program's own sends nothing")

		l.clickAt(words)
		assert.True(t, l.doc.Focused(n), "its label focuses it")
		assert.Equal(t, "60", l.doc.Value(n))
	})
}

func TestRangeTakesItsPlaceInTheTabOrder(t *testing.T) {
	onEachRanger(t, func(t *testing.T, build ranger) {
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

func TestARangesTrackIsItsContentBoxWhateverItHolds(t *testing.T) {
	fill := html.Div(css.Style("width: 30px; height: 20px"), ui.Text("30"))
	n := neutralRanger(css.Style("width: 200px; padding: 0 50px"), fill)
	l := liveDoc(t, n)

	l.clickAt(fill)
	assert.Equal(t, "15", l.doc.Value(n), "the middle of 30 of its 100 points")
}

func TestADragOnARangeSelectsNoText(t *testing.T) {
	n := neutralRanger(ui.Text("one two three"))
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(selectable)}, n, html.P(ui.Text("after")))

	l.drag(alongOf(n, 0.1, 0.5), alongOf(n, 0.9, 0.5))

	assert.Empty(t, l.doc.Selection().Text)
	assert.Equal(t, "90", l.doc.Value(n))
}

func TestRangeReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(slider()), ui.BehaviourOf(neutralRanger()))
	assert.Equal(t, "range", ui.BehaviourOf(neutralRanger()).String())

	plain := ui.Element("x-plain", ui.Text("Volume"))
	ranged := ui.Element("x-range", ui.Range(), ui.Text("Volume"))
	liveDoc(t, html.Div(plain), html.Div(ranged))
	assert.Equal(t, dom.BorderBoxOf(plain).W, dom.BorderBoxOf(ranged).W)
	assert.Equal(t, dom.BorderBoxOf(plain).H, dom.BorderBoxOf(ranged).H)
}

func TestARangesPathIsItsLabelsWhateverTextItShows(t *testing.T) {
	number := html.Span(ui.Text("50"))
	n := neutralRanger(number)
	words := html.Span(ui.Text("Volume"))
	l := liveDoc(t, html.Label(words, n))

	l.auto.Queue(l.idEnding(t, "volume"), automation.ActSet, 40.0)
	l.frames(2)

	assert.Equal(t, "40", l.doc.Value(n))
}
