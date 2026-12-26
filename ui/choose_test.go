package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

const choiceBox = "display: inline-block; box-sizing: border-box; width: 120px; padding: 0; border: 0; " +
	"overflow: auto; font: 16px Go; line-height: 20px"

func choiceSelect(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{css.Style(choiceBox)},
		args...,
	)

	return html.Select(given...)
}

// neutralChoice is an element of no known tag given a choice.
func neutralChoice(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Choose(),
			css.Style(choiceBox),
		},
		args...,
	)

	return ui.Element("x-pick", given...)
}

// onEachChoice runs check on a select and on a neutral element given a
// choice: what one does, the other does.
func onEachChoice(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	t.Run("select", func(t *testing.T) { check(t, choiceSelect) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralChoice) })
}

// classOptions are the options of a hero's class, with args before them.
func classOptions(args ...ui.Arg) []ui.Arg {
	return append(
		args,
		html.Option(ui.Value("w"), ui.Text("Warrior")),
		html.Option(ui.Value("m"), ui.Text("Mage")),
		html.Option(ui.Value("t"), ui.Text("Thief")),
	)
}

func (l *live) click(at geom.Vec2) {
	in := l.win.Input()
	in.SetMouse(at)
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, false)
	l.frames(2)
}

func TestAClickOpensAChoicesListAndAClickInItChooses(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		n := build(classOptions()...)
		l := liveDoc(t, n)
		assert.Equal(t, "w", l.doc.Value(n), "its first option")

		l.clickAt(n)
		assert.True(t, l.doc.Focused(n))
		assert.Empty(t, l.changes)

		box := n.Box()
		second := geom.V2(box.X+20, box.Y+box.H+33)
		l.click(second)

		assert.Equal(t, 1, l.doc.Selected(n))
		assert.Equal(t, "m", l.doc.Value(n))
		assert.Equal(t, []*ui.Node{n}, l.changes)
	})
}

func TestTheKeysAndTypingChoose(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		n := build(classOptions()...)
		l := liveDoc(t, n)
		l.key(input.KeyTab)
		l.doc.Focus(n)
		l.frames(1)

		l.key(input.KeyEnter)
		l.key(input.KeyDown)
		l.key(input.KeyEnter)
		assert.Equal(t, 1, l.doc.Selected(n), "Enter opens, Down moves, Enter chooses")

		l.key(input.KeyEnter)
		l.key(input.KeyDown)
		l.key(input.KeyEscape)
		assert.Equal(t, 1, l.doc.Selected(n), "Escape leaves it as it was")

		l.typed("t")
		assert.Equal(t, 2, l.doc.Selected(n), "typing finds an option")
	})
}

func TestAChoiceShowsItsPlaceholderUntilOneIsChosen(t *testing.T) {
	const sheet = ":invalid { color: rgb(255, 0, 0) !important }"
	onEachChoice(t, func(t *testing.T, build liner) {
		n := build(classOptions(ui.Placeholder("Pick one"), ui.Attr("required", ""))...)
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
		assert.Equal(t, -1, l.doc.Selected(n))
		assert.Equal(t, paintedRed, l.colorOf(t, n), "required and empty")

		l.doc.SetSelected(n, 2)
		l.frames(2)
		assert.Equal(t, "t", l.doc.Value(n))
		assert.NotEqual(t, paintedRed, l.colorOf(t, n))
		assert.Empty(t, l.changes, "the program's own choice says nothing")
	})
}

func TestADisabledChoiceDoesNotOpen(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		off := build(classOptions(ui.Disabled())...)
		fenced := build(classOptions()...)
		l := liveDoc(t, off, html.Fieldset(ui.Attr("disabled", ""), fenced))

		for _, n := range []*ui.Node{off, fenced} {
			l.clickAt(n)
			l.key(input.KeyDown)
			l.key(input.KeyEnter)

			assert.False(t, l.doc.Focused(n))
			assert.Zero(t, l.doc.Selected(n))
		}
	})
}

func TestAClickOnItsLabelFocusesAChoice(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		n := build(classOptions()...)
		words := html.Span(ui.Text("Class"))
		l := liveDoc(t, html.Label(words, n))

		l.clickAt(words)

		assert.True(t, l.doc.Focused(n))
	})
}

func TestAutomationSelectsAChoiceAndNamesItByItsLabel(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		n := build(classOptions()...)
		l := liveDoc(t, html.Label(html.Span(ui.Text("Class")), n))
		assert.Equal(t, []string{"Warrior"}, l.roles(automation.RoleCombo), "what it shows")

		l.auto.Queue(l.idEnding(t, "class"), automation.ActSelect, "Mage")
		l.frames(2)

		assert.Equal(t, 1, l.doc.Selected(n))
	})
}

func TestAChoiceIsAsWideAsItsWidestOption(t *testing.T) {
	const natural = "width: auto"
	wide := func() ui.Arg { return html.Option(ui.Text("A much longer option")) }

	short := neutralChoice(classOptions(css.Style(natural))...)
	long := neutralChoice(classOptions(css.Style(natural), wide())...)
	tag := choiceSelect(classOptions(css.Style(natural), wide())...)
	liveDoc(t, html.Div(short), html.Div(long), html.Div(tag))

	assert.Greater(t, long.Box().W, short.Box().W)
	assert.InDelta(t, tag.Box().W, long.Box().W, 0.01)
	assert.InDelta(t, 20, long.Box().H, 0.01, "one line, its options in the list")
}

func TestAChoiceOfSeveralRowsSelectsInThePage(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build liner) {
		bow := html.Option(ui.Text("Bow"))
		wand := html.Option(ui.Text("Wand"))
		staff := html.Option(ui.Text("Staff"))
		n := build(
			ui.Attr("multiple", ""),
			ui.Attr("size", "3"),
			bow,
			html.Optgroup("Magic", wand, staff),
		)
		l := liveDoc(t, n)
		require.Positive(t, wand.Box().H, "its options are rows of the page")
		assert.GreaterOrEqual(t, n.Box().H, 3*wand.Box().H, "three of its four rows show")
		assert.Less(t, n.Box().H, 4*wand.Box().H, "and not the fourth")
		assert.Empty(t, l.doc.SelectedOptions(n))

		l.clickAt(wand)
		assert.Equal(t, []int{1}, l.doc.SelectedOptions(n))
		assert.Equal(t, []*ui.Node{n}, l.changes)

		l.shifted(input.KeyUp)
		assert.Equal(t, []int{0, 1}, l.doc.SelectedOptions(n), "Shift runs from the last pressed")
	})
}

func TestAChoiceInsideAnotherKeepsItsOptions(t *testing.T) {
	inner := neutralChoice(classOptions()...)
	n := neutralChoice(ui.Attr("multiple", ""), html.Option(ui.Text("One")), html.Div(inner))
	l := liveDoc(t, n)

	l.doc.SetSelectedOptions(n, 0, 1, 2)

	assert.Equal(t, []int{0}, l.doc.SelectedOptions(n))
}

func TestChooseReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, html.Select().Behaviour(), neutralChoice().Behaviour())
	assert.Equal(t, "choice", neutralChoice().Behaviour().String())

	bare := ui.Element("x-bare", ui.Choose(), css.Style("font: 16px Go"), html.Option(ui.Text("Mage")))
	word := html.Span(css.Style("font: 16px Go"), ui.Text("Mage"))
	liveDoc(t, html.Div(bare), html.Div(word))
	assert.InDelta(t, word.Box().W, bare.Box().W, 1, "no room for an arrow, no border")
}

func TestAnInlineFieldKeepsTheBlocksInsideItOffThePage(t *testing.T) {
	inlined := css.Style("display: inline")
	block := func() *ui.Node { return html.Div(css.Style("height: 90px"), ui.Text("inside")) }
	floated := func() *ui.Node { return html.Div(css.Style("float: left; height: 90px"), ui.Text("inside")) }

	for name, inside := range map[string]*ui.Node{"block": block(), "float": floated()} {
		t.Run(name, func(t *testing.T) {
			pick := neutralChoice(inlined, html.Option(ui.Text("Mage")), inside)
			line := html.Div(ui.Text("before "), pick, ui.Text(" after"))
			liveDoc(t, line)

			assert.Less(t, line.Box().H, float32(40), "one line")
		})
	}
}
