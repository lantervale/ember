package ui_test

import (
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestADocumentSaysWhichOfItsElementsHasTheFocus(t *testing.T) {
	first := html.Button(ui.Text("First"))
	second := html.Button(ui.Text("Second"))
	l := liveDoc(t, html.Div(first), second)
	assert.Nil(t, l.doc.FocusedElement())

	l.doc.Focus(first)
	assert.Same(t, first, l.doc.FocusedElement())

	l.doc.Focus(second)
	assert.Same(t, second, l.doc.FocusedElement())

	second.Parent().Remove(second)
	assert.Nil(t, l.doc.FocusedElement(), "what left the Document holds nothing of it")
}
