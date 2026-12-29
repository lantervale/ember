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
	"github.com/lantervale/ember/internal/dom"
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
// choice, with options of either kind: what one does, the others do.
func onEachChoice(t *testing.T, check func(t *testing.T, build, option liner)) {
	t.Helper()
	t.Run("select", func(t *testing.T) { check(t, choiceSelect, html.Option) })
	t.Run("neutral", func(t *testing.T) { check(t, neutralChoice, html.Option) })
	t.Run("neutral options", func(t *testing.T) { check(t, neutralChoice, neutralOption) })
	t.Run("neutral options of a select", func(t *testing.T) { check(t, choiceSelect, neutralOption) })
}

// neutralOption is an element of no known tag given an option, a row of its own.
func neutralOption(args ...ui.Arg) *ui.Node {
	given := append(
		[]ui.Arg{
			ui.Option(),
			css.Style("display: block; min-height: 20px"),
		},
		args...,
	)

	return ui.Element("x-offer", given...)
}

// classOptions are the options of a hero's class, with args before them.
func classOptions(option liner, args ...ui.Arg) []ui.Arg {
	return append(
		args,
		option(ui.Value("w"), ui.Text("Warrior")),
		option(ui.Value("m"), ui.Text("Mage")),
		option(ui.Value("t"), ui.Text("Thief")),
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
	onEachChoice(t, func(t *testing.T, build, option liner) {
		n := build(classOptions(option)...)
		l := liveDoc(t, n)
		assert.Equal(t, "w", l.doc.Value(n), "its first option")

		l.clickAt(n)
		assert.True(t, l.doc.Focused(n))
		assert.Empty(t, l.changes)

		box := l.doc.BorderBox(n)
		second := geom.V2(box.X+20, box.Y+box.H+33)
		l.click(second)

		assert.Equal(t, 1, l.doc.Selected(n))
		assert.Equal(t, "m", l.doc.Value(n))
		assert.Equal(t, []*ui.Node{n}, l.changes)
	})
}

func TestTheKeysAndTypingChoose(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build, option liner) {
		n := build(classOptions(option)...)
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
	onEachChoice(t, func(t *testing.T, build, option liner) {
		n := build(classOptions(option, ui.Placeholder("Pick one"), ui.Attr("required", ""))...)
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
	onEachChoice(t, func(t *testing.T, build, option liner) {
		off := build(classOptions(option, ui.Disabled())...)
		fenced := build(classOptions(option)...)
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
	onEachChoice(t, func(t *testing.T, build, option liner) {
		n := build(classOptions(option)...)
		words := html.Span(ui.Text("Class"))
		l := liveDoc(t, html.Label(words, n))

		l.clickAt(words)

		assert.True(t, l.doc.Focused(n))
	})
}

func TestAutomationSelectsAChoiceAndNamesItByItsLabel(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build, option liner) {
		n := build(classOptions(option)...)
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

	short := neutralChoice(classOptions(html.Option, css.Style(natural))...)
	long := neutralChoice(classOptions(html.Option, css.Style(natural), wide())...)
	tag := choiceSelect(classOptions(html.Option, css.Style(natural), wide())...)
	liveDoc(t, html.Div(short), html.Div(long), html.Div(tag))

	assert.Greater(t, dom.BorderBoxOf(long).W, dom.BorderBoxOf(short).W)
	assert.InDelta(t, dom.BorderBoxOf(tag).W, dom.BorderBoxOf(long).W, 0.01)
	assert.InDelta(t, 20, dom.BorderBoxOf(long).H, 0.01, "one line, its options in the list")
}

func TestAChoiceOfSeveralRowsSelectsInThePage(t *testing.T) {
	onEachChoice(t, func(t *testing.T, build, option liner) {
		bow := option(ui.Text("Bow"))
		wand := option(ui.Text("Wand"))
		staff := option(ui.Text("Staff"))
		n := build(
			ui.Attr("multiple", ""),
			ui.Attr("size", "3"),
			bow,
			html.Optgroup("Magic", wand, staff),
		)
		l := liveDoc(t, n)
		require.Positive(t, l.doc.BorderBox(wand).H, "its options are rows of the page")
		assert.GreaterOrEqual(t, l.doc.BorderBox(n).H, 3*l.doc.BorderBox(wand).H, "three of its four rows show")
		assert.Less(t, l.doc.BorderBox(n).H, 4*l.doc.BorderBox(wand).H, "and not the fourth")
		assert.Empty(t, l.doc.SelectedOptions(n))

		l.clickAt(wand)
		assert.Equal(t, []int{1}, l.doc.SelectedOptions(n))
		assert.Equal(t, []*ui.Node{n}, l.changes)

		l.shifted(input.KeyUp)
		assert.Equal(t, []int{0, 1}, l.doc.SelectedOptions(n), "Shift runs from the last pressed")
	})
}

func TestAChoiceInsideAnotherKeepsItsOptions(t *testing.T) {
	inner := neutralChoice(classOptions(html.Option)...)
	n := neutralChoice(ui.Attr("multiple", ""), html.Option(ui.Text("One")), html.Div(inner))
	l := liveDoc(t, n)

	l.doc.SetSelectedOptions(n, 0, 1, 2)

	assert.Equal(t, []int{0}, l.doc.SelectedOptions(n))
}

func TestAnOptionReadsBackAndGivesNoLook(t *testing.T) {
	offer := ui.Element("x-offer", ui.Option(), ui.Text("Mage"))
	word := html.Span(ui.Text("Mage"))
	liveDoc(t, html.Div(offer), html.Div(word))

	assert.Equal(t, ui.BehaviourOf(html.Option()), ui.BehaviourOf(offer))
	assert.Equal(t, "option", ui.BehaviourOf(offer).String())
	assert.Equal(t, dom.BorderBoxOf(word).W, dom.BorderBoxOf(offer).W, "no padding of an option's")
}

func TestADisabledNeutralOptionIsNotChosen(t *testing.T) {
	n := neutralChoice(
		neutralOption(ui.Value("w"), ui.Text("Warrior"), ui.Disabled()),
		neutralOption(ui.Value("m"), ui.Text("Mage")),
	)
	l := liveDoc(t, n)

	assert.Equal(t, "m", l.doc.Value(n))
	assert.True(t, dom.StateOf(n.Children()[0]).Has(dom.Disabled))
}

func TestChooseReadsBackAndGivesNoLook(t *testing.T) {
	assert.Equal(t, ui.BehaviourOf(html.Select()), ui.BehaviourOf(neutralChoice()))
	assert.Equal(t, "choice", ui.BehaviourOf(neutralChoice()).String())

	bare := ui.Element("x-bare", ui.Choose(), css.Style("font: 16px Go"), html.Option(ui.Text("Mage")))
	word := html.Span(css.Style("font: 16px Go"), ui.Text("Mage"))
	liveDoc(t, html.Div(bare), html.Div(word))
	assert.InDelta(t, dom.BorderBoxOf(word).W, dom.BorderBoxOf(bare).W, 1, "no room for an arrow, no border")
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

			assert.Less(t, dom.BorderBoxOf(line).H, float32(40), "one line")
		})
	}
}
