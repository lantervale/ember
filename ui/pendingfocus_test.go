package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

func TestAFocusAskedBeforeAnElementShowsTakesOnceItIsLaidOut(t *testing.T) {
	ok := html.Button(ui.Text("OK"))
	other := html.Button(ui.Text("Other"))
	panel := html.Div(css.Style("display: none"), ok, other)
	l := liveDoc(t, panel)
	css.SetStyle(panel, "display: block")
	l.doc.Focus(ok)
	assert.False(t, l.doc.Focused(ok), "not laid out yet, it can't take the focus at once")
	l.frames(2)
	assert.True(t, l.doc.Focused(ok), "laid out, it has it")

	css.SetStyle(panel, "display: none")
	l.frames(2)
	css.SetStyle(panel, "display: block")
	l.doc.Focus(ok)
	l.doc.Focus(other)
	l.frames(2)
	assert.True(t, l.doc.Focused(other), "a later Focus replaces the pending one")
}

func TestAPendingFocusIsDroppedWhenItsElementLeaves(t *testing.T) {
	ok := html.Button(ui.Text("OK"))
	l := liveDoc(t, html.Div())
	body := l.doc.Body()
	body.Append(ok)
	l.doc.Focus(ok)
	body.Remove(ok)
	l.frames(2)
	body.Append(ok)
	l.frames(2)
	assert.False(t, l.doc.Focused(ok), "gone before it could take the focus, it doesn't take it on coming back")
}
