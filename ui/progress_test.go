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

const progressBox = "display: inline-block; width: 100px; height: 10px"

func progressTag(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{css.Style(progressBox)},
		args...,
	)

	return html.Progress(given...)
}

// neutralProgress is an element of no known tag that says how far
// something is.
func neutralProgress(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.ShowProgress(),
			css.Style(progressBox),
		},
		args...,
	)

	return ui.Element("x-bar", given...)
}

// onEachProgress runs check on a progress and on a neutral element given
// what it does: what one does, the other does.
func onEachProgress(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("progress", func(t *testing.T) { check(t, progressTag) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralProgress) })
}

func TestAProgressTellsAutomationItsShareOfItsMax(t *testing.T) {
	onEachProgress(t, func(t *testing.T, build liner) {
		cases := map[string]struct {
			value, most string
			share       float64
		}{
			"of a max":        {value: "30", most: "120", share: 0.25},
			"past its max":    {value: "200", most: "120", share: 1},
			"below nothing":   {value: "-5", most: "120", share: 0},
			"not a number":    {value: "soon", most: "120", share: 0},
			"a max of no use": {value: "0.5", most: "0", share: 0},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				n := build(ui.ID("load"), ui.Value(c.value), ui.Attr("max", c.most))
				l := liveDoc(t, n)

				got := recordedAs(t, l, "load")

				assert.Equal(t, automation.RoleBar, got.Role)
				assert.InDelta(t, c.share, got.Value, 1e-6)
			})
		}

		half := build(ui.ID("half"), ui.Value("0.5"))
		l := liveDoc(t, half)
		assert.InDelta(t, 0.5, recordedAs(t, l, "half").Value, 1e-6, "out of 1 without a max")
	})
}

func TestAProgressIsNamedByItsLabelNeverByTheTextInIt(t *testing.T) {
	onEachProgress(t, func(t *testing.T, build liner) {
		around := build(ui.Value("0.5"), ui.Text("50%"))
		named := build(ui.ID("save"), ui.Value("0.5"))
		aria := build(ui.Attr("aria-label", "Upload"), ui.Text("50%"))
		l := liveDoc(t,
			html.Label(html.Span(ui.Text("Loading")), around),
			html.Label(ui.For("save"), ui.Text("Saving")),
			named,
			aria,
		)

		assert.Equal(t, "Saving", recordedAs(t, l, "save").Label)
		assert.Equal(t, automation.RoleBar, recordedAs(t, l, "upload").Role)
		assert.Contains(t, l.roles(automation.RoleBar), "Loading")
	})
}

func TestAProgressWithoutAValueIsIndeterminate(t *testing.T) {
	const sheet = ":indeterminate { color: rgb(255, 0, 0) !important }"
	onEachProgress(t, func(t *testing.T, build liner) {
		n := build(ui.ID("load"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
		assert.Equal(t, paintedRed, l.colorOf(t, n))
		assert.Nil(t, recordedAs(t, l, "load").Value)

		n.SetAttr("value", "0.5")
		l.frames(2)
		assert.NotEqual(t, paintedRed, l.colorOf(t, n))
		assert.InDelta(t, 0.5, recordedAs(t, l, "load").Value, 1e-6)

		n.RemoveAttr("value")
		l.frames(2)
		assert.Equal(t, paintedRed, l.colorOf(t, n), "going on again")
	})
}

func TestAProgressTakesNoFocusAndNoClick(t *testing.T) {
	onEachProgress(t, func(t *testing.T, build liner) {
		before := html.Button(ui.Text("Before"))
		n := build(ui.Value("0.5"))
		after := html.Button(ui.Text("After"))
		l := liveDoc(t, before, n, after)

		l.clickAt(n)
		assert.False(t, l.doc.Focused(n))
		assert.Empty(t, l.clicks)

		l.doc.Focus(before)
		l.key(input.KeyTab)
		assert.True(t, l.doc.Focused(after), "Tab goes past it")
	})
}

func TestAClickOnAProgresssLabelMovesNoFocus(t *testing.T) {
	onEachProgress(t, func(t *testing.T, build liner) {
		held := html.Button(ui.Text("Held"))
		words := html.Span(ui.Text("Loading"))
		n := build(ui.Value("0.5"))
		field := html.Input()
		l := liveDoc(t, held, html.Label(words, n, field))
		l.doc.Focus(held)
		l.frames(1)

		l.clickAt(words)

		assert.False(t, l.doc.Focused(n))
		assert.False(t, l.doc.Focused(field), "the label names the first of the two")
		assert.Empty(t, l.clicks)
	})
}

func TestALabelRoundAMeterNamesIt(t *testing.T) {
	meter := html.Meter(ui.ID("life"), ui.Value("0.6"))
	l := liveDoc(t, html.Label(ui.Text("Life"), meter))

	assert.Equal(t, "Life", recordedAs(t, l, "life").Label)
}

func TestShowProgressReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Progress()), ui.BehaviourOf(neutralProgress()))
	assert.Equal(t, "progress", ui.BehaviourOf(neutralProgress()).String())

	bare := ui.Element("x-bare", ui.ShowProgress(), ui.Text("50%"))
	word := html.Span(ui.Text("50%"))
	liveDoc(t, html.Div(bare), html.Div(word))
	assert.InDelta(t, dom.BorderBoxOf(word).W, dom.BorderBoxOf(bare).W, 0.01, "what is in it shows, and nothing else")
}

func TestASheetSizesAProgresssFillByItsValue(t *testing.T) {
	const sheet = `.fill { display: block; width: calc(var(--share) * 100%) }
x-bar { --share: calc(attr(value type(<number>), 0) / attr(max type(<number>), 1)) }`
	fill := html.Span(ui.Class("fill"))
	n := neutralProgress(ui.Value("30"), ui.Attr("max", "120"), fill)
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
	assert.InDelta(t, 25, l.doc.BorderBox(fill).W, 0.01)

	n.SetAttr("value", "90")
	l.frames(2)
	assert.InDelta(t, 75, l.doc.BorderBox(fill).W, 0.01)
}
