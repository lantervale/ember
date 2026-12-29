package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func TestAPressIsAClickEnterAndSpaceWhileItHasTheFocus(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	s := stageOf(card)

	s.click(card)
	assert.Equal(t, 1, pressed.n, "a click")

	s.key(input.KeyEnter)
	assert.Equal(t, 2, pressed.n, "Enter with the focus")

	s.key(input.KeySpace)
	assert.Equal(t, 3, pressed.n, "Space with the focus")
}

func TestAPressTakesItsPlaceInTheTabOrder(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, card)
	s.click(first)

	s.key(input.KeyTab)

	assert.True(t, s.doc.Focused(card))
}

func TestALabelRoundAPressPressesIt(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	around := html.Label(card)
	s := stageOf(around)

	s.click(around)

	assert.Equal(t, 1, pressed.n)
}

func TestALabelNamingAPressPressesIt(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.ID("card"), ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	naming := html.Label(ui.For("card"), ui.Text("Buy a lantern"))
	s := stageOf(card, naming)

	s.click(naming)

	assert.Equal(t, 1, pressed.n)
}

func TestADisabledPressTakesNoPressAndNoFocus(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Disabled(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	s := stageOf(card)

	s.click(card)
	s.key(input.KeyTab)

	assert.Zero(t, pressed.n)
	assert.False(t, s.doc.Focused(card))
}

func TestATypeSubmitSubmitsItsFormAndEnterInAFieldPressesIt(t *testing.T) {
	var submitted counter
	field := html.Input(ui.Type("text"))
	buy := ui.Element("buy-button", ui.Press(), ui.Type("submit"), ui.Text("Buy"))
	form := html.Form(ui.OnSubmit(submitted.call), field, buy)
	s := stageOf(form)

	s.click(buy)
	assert.Equal(t, 1, submitted.n, "a click on it")

	s.click(field)
	s.key(input.KeyEnter)
	assert.Equal(t, 2, submitted.n, "Enter in a field of the form")
}

func TestAButtonWithNoTypeSubmitsItsFormAndAPressDoesNot(t *testing.T) {
	var submitted counter
	button := html.Button(ui.Text("Buy"))
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"))
	form := html.Form(ui.OnSubmit(submitted.call), button, card)
	s := stageOf(form)

	s.click(card)
	assert.Zero(t, submitted.n, "an element given press, with no type")

	s.click(button)
	assert.Equal(t, 1, submitted.n, "a button with no type")
}

func TestATypeResetEmptiesTheFieldItsAriaControlsNames(t *testing.T) {
	field := html.Input(ui.ID("name"), ui.Type("text"), ui.Value("Ember"))
	wipe := ui.Element("wipe-button", ui.Press(), ui.Type("reset"), ui.Attr("aria-controls", "name"), ui.Text("Clear"))
	s := stageOf(field, wipe)

	s.click(wipe)

	assert.Empty(t, s.doc.Value(field))
}

func TestATypeResetEmptiesTheFieldBesideIt(t *testing.T) {
	field := html.Input(ui.Type("text"), ui.Value("Ember"))
	wipe := ui.Element("wipe-button", ui.Press(), ui.Type("reset"), ui.Text("Clear"))
	s := stageOf(html.Div(field, wipe))

	s.click(wipe)

	assert.Empty(t, s.doc.Value(field))
}

func TestAnInputOfTypeResetPressesAndEmptiesNothing(t *testing.T) {
	var pressed counter
	field := html.Input(ui.Type("text"), ui.Value("Ember"))
	reset := html.Input(ui.Type("reset"), ui.OnClick(pressed.call))
	s := stageOf(html.Div(field, reset))

	s.click(reset)

	assert.Equal(t, 1, pressed.n)
	assert.Equal(t, "Ember", s.doc.Value(field))
}

func TestAPressInADialogWithFormmethodDialogClosesItWithItsValue(t *testing.T) {
	answer := ui.Element("answer", ui.Press(), ui.Attr("formmethod", "dialog"), ui.Value("quit"), ui.Text("Quit"))
	dialog := ui.Element("quit-panel", ui.Modal(), answer)
	s := stageOf(dialog)
	s.doc.ShowModal(dialog)
	s.frames(2)

	s.click(answer)

	assert.False(t, s.doc.Open(dialog))
}

func TestAPressIsEnabledAndOptionalNeverRequired(t *testing.T) {
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"))
	s := stageOf(card)

	assert.True(t, s.matches(selector.Any().Enabled(), card))
	assert.True(t, s.matches(selector.Any().Optional(), card))
	assert.False(t, s.matches(selector.Any().Required(), card))
}

func TestATabIndexGivesAnyElementTheFocusAndAClick(t *testing.T) {
	var clicked counter
	plain := ui.Element("plain", ui.TabIndex(0), ui.Text("Plain"), ui.OnClick(clicked.call))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, plain)
	s.click(first)

	s.key(input.KeyTab)
	assert.True(t, s.doc.Focused(plain))

	s.click(plain)
	assert.Equal(t, 1, clicked.n)
	assert.Equal(t, "", ui.BehaviourOf(plain).String(), "and nothing more")
}

// TestAGapATabIndexElementWithDisabledTakesNoFocusButOneClick holds today's
// behaviour of a gap (docs/05-ui/10-missing.md, Forms): in Chrome such an
// element still takes the focus. Whoever fixes it changes this test.
func TestAGapATabIndexElementWithDisabledTakesNoFocusButOneClick(t *testing.T) {
	var clicked counter
	plain := ui.Element("plain", ui.TabIndex(0), ui.Disabled(), ui.Text("Plain"), ui.OnClick(clicked.call))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, plain)
	s.click(first)

	s.key(input.KeyTab)
	assert.False(t, s.doc.Focused(plain))

	s.click(plain)
	assert.Equal(t, 1, clicked.n)
}
