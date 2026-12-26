package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func TestACheckIsCheckedAndUncheckedByAClickAndBySpaceAndTellsIt(t *testing.T) {
	var edited, changed counter
	torch := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"), ui.OnInput(edited.call), ui.OnChange(changed.call))
	s := stageOf(torch)

	s.click(torch)
	assert.True(t, s.doc.Checked(torch), "a click checks it")
	assert.Equal(t, 1, edited.n)
	assert.Equal(t, 1, changed.n)

	s.key(input.KeySpace)
	assert.False(t, s.doc.Checked(torch), "Space unchecks it")
	assert.Equal(t, 2, edited.n)
	assert.Equal(t, 2, changed.n)
}

func TestACheckTakesItsPlaceInTheTabOrder(t *testing.T) {
	torch := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, torch)
	s.click(first)

	s.key(input.KeyTab)

	assert.True(t, s.doc.Focused(torch))
}

func TestALabelRoundACheckChecksIt(t *testing.T) {
	box := ui.Element("check-box", ui.Check(), ui.Text("x"))
	row := html.Label(html.Span(ui.Text("Fullscreen")), box)
	s := stageOf(row)

	s.click(row.Children()[0])

	assert.True(t, s.doc.Checked(box))
}

func TestACheckStartsCheckedByUiChecked(t *testing.T) {
	torch := ui.Element("torch-toggle", ui.Check(), ui.Checked(true), ui.Text("Torch"))
	s := stageOf(torch)

	assert.True(t, s.doc.Checked(torch))
}

func TestADisabledCheckKeepsItsStateAndTakesNoFocus(t *testing.T) {
	torch := ui.Element("torch-toggle", ui.Check(), ui.Checked(true), ui.Disabled(), ui.Text("Torch"))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, torch)
	s.click(first)

	s.click(torch)
	s.key(input.KeyTab)

	assert.True(t, s.doc.Checked(torch))
	assert.False(t, s.doc.Focused(torch))
	assert.True(t, s.matches(selector.Any().Disabled(), torch))
}

func TestSetCheckedSetsItWithoutEvents(t *testing.T) {
	var changed counter
	torch := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"), ui.OnChange(changed.call))
	s := stageOf(torch)

	s.doc.SetChecked(torch, true)
	s.frames(1)

	assert.True(t, s.doc.Checked(torch))
	assert.Zero(t, changed.n)
	assert.True(t, s.matches(selector.Any().Checked(), torch))
}

func TestAnIndeterminateCheckShowsAsNeitherUntilItsNextClick(t *testing.T) {
	torch := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"))
	s := stageOf(torch)

	s.doc.SetIndeterminate(torch, true)
	assert.True(t, s.matches(selector.Any().Indeterminate(), torch))

	s.click(torch)
	assert.False(t, s.matches(selector.Any().Indeterminate(), torch))
}

func TestARequiredCheckHoldsItsFormUntilItIsChecked(t *testing.T) {
	var submitted counter
	torch := ui.Element("torch-toggle", ui.Check(), ui.Attr("required", ""), ui.Text("Torch"))
	send := html.Button(ui.Text("Send"))
	form := html.Form(ui.OnSubmit(submitted.call), torch, send)
	s := stageOf(form)
	assert.True(t, s.matches(selector.Any().Invalid(), torch))

	s.click(send)
	assert.Zero(t, submitted.n, "held while it is not checked")

	s.click(torch)
	assert.True(t, s.matches(selector.Any().Valid(), torch))

	s.click(send)
	assert.Equal(t, 1, submitted.n)
}

func TestAButtonGivenCheckSubmitsNoForm(t *testing.T) {
	var submitted counter
	toggle := html.Button(ui.Check(), ui.Text("Torch"))
	form := html.Form(ui.OnSubmit(submitted.call), toggle)
	s := stageOf(form)

	s.click(toggle)

	assert.Zero(t, submitted.n)
	assert.True(t, s.doc.Checked(toggle))
}

func TestACheckIsRequiredWithTheAttributeOptionalWithoutAndEnabledUntilDisabled(t *testing.T) {
	needed := ui.Element("needed", ui.Check(), ui.Attr("required", ""), ui.Text("a"))
	free := ui.Element("free", ui.Check(), ui.Text("b"))
	off := ui.Element("off", ui.Check(), ui.Disabled(), ui.Text("c"))
	s := stageOf(needed, free, off)

	assert.True(t, s.matches(selector.Any().Required(), needed))
	assert.False(t, s.matches(selector.Any().Optional(), needed))
	assert.True(t, s.matches(selector.Any().Optional(), free))
	assert.True(t, s.matches(selector.Any().Enabled(), free))
	assert.False(t, s.matches(selector.Any().Enabled(), off))
}
