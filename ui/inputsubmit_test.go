package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func TestAnInputOfTypeSubmitIsItsFormsSubmitButton(t *testing.T) {
	name := html.Input()
	other := html.Input()
	plain := html.Input(ui.Type("button"), ui.Value("Plain"))
	send := html.Input(ui.Type("submit"), ui.Value("Send"))
	later := html.Button(ui.Text("Later"))
	form := html.Form(name, other, plain, send, later)
	l := liveDoc(t, form)

	l.clickAt(plain)
	assert.Empty(t, l.submitted(), "an input of type button submits nothing")

	l.clickAt(send)
	assert.Equal(t, []*ui.Node{form}, l.submitted(), "a click submits once")

	l.clicks, l.submits = nil, nil
	l.clickAt(name)
	l.typed("a")
	l.key(input.KeyEnter)
	assert.Contains(t, l.clicks, send, "the first submit button is the default one")
	assert.NotContains(t, l.clicks, later)
	assert.ElementsMatch(t, []*ui.Node{name, form}, l.submitted(), "the field's own, then the form's, once")
}

func TestAnInputOfTypeResetEmptiesNoFieldBesideIt(t *testing.T) {
	field := html.Input(ui.Value("crypt"))
	reset := html.Input(ui.Type("reset"), ui.Value("Reset"))
	l := liveDoc(t, html.Form(field, reset))

	l.clickAt(reset)

	assert.Equal(t, "crypt", l.doc.Value(field))
	assert.Empty(t, l.submitted())
}
