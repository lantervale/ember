package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

// programChecks are the ways a program makes what Space ticks.
var programChecks = map[string]func() *ui.Node{ //nolint:gochecknoglobals // the rows of the tests
	"an element given Check": func() *ui.Node { return ui.Element("torch-toggle", ui.Check(), ui.Text("Torch")) },
	"a checkbox":             func() *ui.Node { return html.Input(ui.Type("checkbox")) },
	"a switch":               func() *ui.Node { return html.Input(ui.Type("checkbox"), ui.Attr("switch", "")) },
	"a radio":                func() *ui.Node { return html.Input(ui.Type("radio")) },
}

func TestSpaceAloneTicksACheckOfAProgram(t *testing.T) {
	for name, made := range programChecks {
		t.Run(name, func(t *testing.T) {
			check := made()
			d, press := focusedIn(false, check)

			press(input.KeyEnter)
			press(input.KeyPadEnter)
			assert.False(t, d.Checked(check))

			press(input.KeySpace)
			assert.True(t, d.Checked(check))
		})
	}
}

func TestEnterOnACheckOfAProgramSubmitsItsForm(t *testing.T) {
	for name, made := range programChecks {
		t.Run(name, func(t *testing.T) {
			check := made()
			submitted := 0
			form := html.Form(
				check,
				html.Button(ui.Text("send")),
				ui.OnSubmit(func() { submitted++ }),
			)
			d, press := focusedIn(false, form)
			d.Focus(check)

			press(input.KeyEnter)

			assert.Equal(t, 1, submitted)
			assert.False(t, d.Checked(check))
		})
	}
}

func TestEnterOnACheckOfNoFormIsTheProgramsOwn(t *testing.T) {
	for name, made := range programChecks {
		t.Run(name, func(t *testing.T) {
			check := made()
			heard := 0
			ui.OnKey(func() { heard++ }).Apply(check)
			_, press := focusedIn(false, check, html.Div())

			press(input.KeyEnter)

			assert.Equal(t, 1, heard)
		})
	}
}

func TestEnterPressesAButtonThatPlaysARadio(t *testing.T) {
	button := html.Button(ui.Attr("role", "radio"), ui.Attr("aria-checked", "false"), ui.Text("Free"))
	pressed := 0
	ui.OnClick(func() { pressed++ }).Apply(button)
	_, press := focusedIn(false, button)

	press(input.KeyEnter)

	assert.Equal(t, 1, pressed)
	checked, _ := button.Attr("aria-checked")
	assert.Equal(t, "true", checked)
}
