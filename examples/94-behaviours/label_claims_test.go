package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func TestAClickOnALabelFocusesAndClicksTheControlItNames(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.ID("card"), ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	words := html.Label(ui.For("card"), ui.Text("Buy a lantern"))
	s := stageOf(card, words)

	s.click(words)

	assert.Equal(t, 1, pressed.n)
	assert.True(t, s.doc.Focused(card))
}

func TestALabelsControlIsTheFirstInsideItWithoutFor(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	row := ui.Element("setting-row", ui.Labels(), html.Span(ui.Text("Buy")), card)
	s := stageOf(row)

	s.click(row.Children()[0])

	assert.Equal(t, 1, pressed.n)
}

func TestALabelsControlCanBeAnyTagOfHTMLOrAGivenBehaviour(t *testing.T) {
	box := html.Input(ui.Type("checkbox"))
	slider := ui.Element("volume", ui.Range(), css.Style(barLook), ui.Text(" "))
	line := html.Input(ui.Type("text"))
	tests := map[string]*ui.Node{"checkbox": box, "range": slider, "text": line}
	for name, control := range tests {
		t.Run(name, func(t *testing.T) {
			row := ui.Element("row", ui.Labels(), html.Span(ui.Text("Name")), control)
			s := stageOf(row)

			s.click(row.Children()[0])

			assert.True(t, s.doc.Focused(control))
		})
	}
}

func TestALabelTakesNoFocusAndSendsNoClickOfItsOwn(t *testing.T) {
	var clicked counter
	box := ui.Element("check-box", ui.Check(), ui.Text("x"))
	row := ui.Element("row", ui.Labels(), ui.OnClick(clicked.call), html.Span(ui.Text("Name")), box)
	s := stageOf(row)

	s.click(row.Children()[0])

	assert.False(t, s.doc.Focused(row))
	assert.Zero(t, clicked.n)
}

func TestAClickOnTheControlInsideAlabelWorksItOnce(t *testing.T) {
	var changed counter
	box := ui.Element("check-box", ui.Check(), ui.Text("x"), ui.OnChange(changed.call))
	row := ui.Element("row", ui.Labels(), html.Span(ui.Text("Name")), box)
	s := stageOf(row)

	s.click(box)

	assert.Equal(t, 1, changed.n)
	assert.True(t, s.doc.Checked(box))
}

func TestALabelCannotNameAnotherLabel(t *testing.T) {
	var pressed counter
	card := ui.Element("shop-card", ui.Press(), ui.Text("Lantern"), ui.OnClick(pressed.call))
	inner := html.Label(ui.ID("inner"), card)
	outer := html.Label(ui.For("inner"), ui.Text("Outer"))
	s := stageOf(inner, outer)

	s.click(outer)

	assert.Zero(t, pressed.n)
}

func TestALabelNamingItselfLoopsNoClick(t *testing.T) {
	loop := html.Label(ui.ID("a"), ui.For("a"), ui.Text("Loop"))
	s := stageOf(loop)

	s.click(loop)

	assert.NotNil(t, s.doc.ByID("a"))
}

func TestLabelsIsWhatTheElementDoesAndLabelBuildsHTMLsLabel(t *testing.T) {
	assert.Equal(t, "label", ui.BehaviourOf(ui.Element("row", ui.Labels())).String())
	assert.Equal(t, "label", ui.BehaviourOf(html.Label()).String())
	assert.Equal(t, "label", html.Label().TagName())
}
