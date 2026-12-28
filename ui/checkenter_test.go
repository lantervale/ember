package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func TestSpaceAloneTicksACheckOfAProgram(t *testing.T) {
	check := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"))
	d, press := focusedIn(false, check)

	press(input.KeyEnter)
	assert.False(t, d.Checked(check))

	press(input.KeySpace)
	assert.True(t, d.Checked(check))
}

func TestEnterOnACheckOfAProgramSubmitsItsFormElseIsTheProgramsOwn(t *testing.T) {
	check := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"))
	submitted, heard := 0, 0
	form := html.Form(
		check,
		html.Button(ui.Text("send")),
		ui.OnSubmit(func() { submitted++ }),
		ui.OnKey(func() { heard++ }),
	)
	d, press := focusedIn(false, form)
	d.Focus(check)
	press(input.KeyEnter)
	assert.Equal(t, 1, submitted)
	assert.False(t, d.Checked(check))

	alone := ui.Element("torch-toggle", ui.Check(), ui.Text("Torch"))
	_, press = focusedIn(false, alone, html.Div())
	ui.OnKey(func() { heard++ }).Apply(alone)
	heard = 0
	press(input.KeyEnter)
	assert.Equal(t, 1, heard)
}
