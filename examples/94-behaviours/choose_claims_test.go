package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func classPick(args ...ui.Arg) *ui.Node {
	all := []ui.Arg{
		ui.Choose(),
		html.Option(ui.Value("warrior"), ui.Text("Warrior")),
		html.Option(ui.Value("mage"), ui.Text("Mage")),
		html.Option(ui.Value("thief"), ui.Text("Thief")),
	}

	return ui.Element("class-pick", append(all, args...)...)
}

func TestAChoiceOffersItsOptionsAndStartsWithNothingChosenWithAPlaceholder(t *testing.T) {
	pick := classPick(ui.Placeholder("Pick a class"))
	s := stageOf(pick)

	assert.Equal(t, -1, s.doc.Selected(pick))
}

func TestAClickOpensTheListAndTheArrowsAndEnterChoose(t *testing.T) {
	var changed counter
	pick := classPick(ui.Placeholder("Pick a class"), ui.OnChange(changed.call))
	s := stageOf(pick)

	s.click(pick)
	s.key(input.KeyDown)
	s.key(input.KeyEnter)

	assert.Equal(t, "mage", s.doc.Value(pick), "Down goes to the option after the first")
	assert.Equal(t, 1, changed.n)
}

func TestSetSelectedChoosesByPlaceAndValueReadsItBack(t *testing.T) {
	pick := classPick()
	s := stageOf(pick)

	s.doc.SetSelected(pick, 2)

	assert.Equal(t, 2, s.doc.Selected(pick))
	assert.Equal(t, "thief", s.doc.Value(pick))
}

func TestAChoiceWithMultipleIsAListboxChosenByPlaces(t *testing.T) {
	pick := classPick(ui.Attr("multiple", ""))
	s := stageOf(pick)

	s.doc.SetSelectedOptions(pick, 0, 2)

	assert.Equal(t, []int{0, 2}, s.doc.SelectedOptions(pick))
}

func TestARequiredChoiceIsInvalidUntilAnOptionIsChosen(t *testing.T) {
	pick := classPick(ui.Placeholder("Pick"), ui.Attr("required", ""))
	s := stageOf(pick)
	assert.True(t, s.matches(selector.Any().Invalid(), pick))

	s.doc.SetSelected(pick, 1)

	assert.True(t, s.matches(selector.Any().Valid(), pick))
}

func TestADisabledChoiceTakesNoPressAndNoFocus(t *testing.T) {
	pick := classPick(ui.Placeholder("Pick"), ui.Disabled())
	s := stageOf(pick)

	s.click(pick)

	assert.False(t, s.doc.Focused(pick))
	assert.Equal(t, -1, s.doc.Selected(pick))
}

func TestAChoiceIsAsWideAsItsWidestOption(t *testing.T) {
	short := ui.Element("a", ui.Choose(), html.Option(ui.Text("Ox")))
	long := ui.Element("b", ui.Choose(), html.Option(ui.Text("Ox")), html.Option(ui.Text("A much longer option")))
	s := stageOf(short, long)

	assert.Greater(t, s.doc.BorderBox(long).W, s.doc.BorderBox(short).W)
}
