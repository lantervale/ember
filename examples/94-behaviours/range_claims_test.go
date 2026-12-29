package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

const barLook = "display: block; width: 200px; height: 20px"

func volumeBar(args ...ui.Arg) *ui.Node {
	all := []ui.Arg{ui.Range(), css.Style(barLook), ui.Text(" ")}

	return ui.Element("volume-bar", append(all, args...)...)
}

func TestARangeHoldsItsStartingValueOrItsMiddle(t *testing.T) {
	set := volumeBar(ui.Value("70"))
	bare := volumeBar()
	s := stageOf(set, bare)

	assert.Equal(t, "70", s.doc.Value(set))
	assert.Equal(t, "50", s.doc.Value(bare))
}

func TestAPressPutsTheNumberWhereThePointerIsAlongTheBar(t *testing.T) {
	bar := volumeBar()
	s := stageOf(bar)

	s.click(bar)

	assert.Equal(t, "50", s.doc.Value(bar))
}

func TestTheKeysStepARangeAndGoToItsEnds(t *testing.T) {
	bar := volumeBar(ui.Value("50"))
	s := stageOf(bar)
	s.click(bar)

	s.key(input.KeyRight)
	assert.Equal(t, "51", s.doc.Value(bar), "Right")

	s.key(input.KeyLeft)
	s.key(input.KeyLeft)
	assert.Equal(t, "49", s.doc.Value(bar), "Left")

	s.key(input.KeyHome)
	assert.Equal(t, "0", s.doc.Value(bar), "Home")

	s.key(input.KeyEnd)
	assert.Equal(t, "100", s.doc.Value(bar), "End")
}

func TestPageUpAndPageDownGoByATenthOfTheRange(t *testing.T) {
	bar := volumeBar()
	s := stageOf(bar)
	s.click(bar)

	s.key(input.KeyPageUp)
	assert.Equal(t, "60", s.doc.Value(bar))

	s.key(input.KeyPageDown)
	s.key(input.KeyPageDown)
	assert.Equal(t, "40", s.doc.Value(bar))
}

func TestARangeTellsEachStepAndTheEndOfAKeyOrAPress(t *testing.T) {
	var edited, changed counter
	bar := volumeBar(ui.OnInput(edited.call), ui.OnChange(changed.call))
	s := stageOf(bar)
	s.click(bar)
	before := edited.n

	s.key(input.KeyRight)

	assert.Greater(t, edited.n, before, "a step sends Edited")
	assert.Positive(t, changed.n, "a key, or letting go, sends Changed")
}

func TestARangeTakesMinMaxAndStep(t *testing.T) {
	bar := volumeBar(ui.Attr("min", "10"), ui.Attr("max", "20"), ui.Attr("step", "5"), ui.Value("10"))
	s := stageOf(bar)
	s.click(bar)
	assert.Equal(t, "15", s.doc.Value(bar), "a press in the middle")

	s.key(input.KeyLeft)
	assert.Equal(t, "10", s.doc.Value(bar), "one step is 5")

	s.key(input.KeyEnd)
	assert.Equal(t, "20", s.doc.Value(bar))

	s.key(input.KeyRight)
	assert.Equal(t, "20", s.doc.Value(bar), "held to the bounds")
}

func TestARangeTakesItsPlaceInTheTabOrder(t *testing.T) {
	bar := volumeBar()
	first := html.Input(ui.Type("text"))
	s := stageOf(first, bar)
	s.click(first)

	s.key(input.KeyTab)

	assert.True(t, s.doc.Focused(bar))
}

func TestADisabledRangeKeepsItsNumberAndTakesNoFocus(t *testing.T) {
	bar := volumeBar(ui.Value("30"), ui.Disabled())
	s := stageOf(bar)

	s.click(bar)

	assert.Equal(t, "30", s.doc.Value(bar))
	assert.False(t, s.doc.Focused(bar))
}

func TestSetValueSetsARangeWithoutEvents(t *testing.T) {
	var edited, changed counter
	bar := volumeBar(ui.OnInput(edited.call), ui.OnChange(changed.call))
	s := stageOf(bar)

	s.doc.SetValue(bar, "80")

	assert.Equal(t, "80", s.doc.Value(bar))
	assert.Zero(t, edited.n)
	assert.Zero(t, changed.n)
}

func TestARangeRunsFromTheRightInADirectionRtlElement(t *testing.T) {
	bar := volumeBar(css.Style(barLook + "; direction: rtl"))
	s := stageOf(bar)
	box := s.doc.BorderBox(bar)
	left := box.Center()
	left.X = box.X + 4

	in := s.win.Input()
	in.SetMouse(left)
	s.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	s.frames(1)
	in.SetMouseButton(input.MouseLeft, false)
	s.frames(2)

	value := s.doc.Value(bar)
	assert.Greater(t, len(value), 1, "near the left end of an rtl bar the number is high: %s", value)
}

func TestALabelGivesARangeTheFocus(t *testing.T) {
	bar := volumeBar(ui.ID("volume"))
	label := html.Label(ui.For("volume"), ui.Text("Volume"))
	s := stageOf(label, bar)

	s.click(label)

	assert.True(t, s.doc.Focused(bar))
}
