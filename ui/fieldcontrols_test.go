package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// A control character in a value is kept, shows nothing, and is still one step of the caret.
func TestAFieldKeepsAControlCharacterAndDrawsNothingForIt(t *testing.T) {
	const value = "a\x18b"
	for name, field := range map[string]*ui.Node{
		"a line":  html.Input(),
		"an area": html.Textarea(),
	} {
		t.Run(name, func(t *testing.T) {
			l := liveDoc(t, field)
			l.frames(1)
			l.doc.SetValue(field, value)
			l.doc.Focus(field)
			l.frames(1)
			assert.Equal(t, value, l.doc.Value(field))
			assert.Equal(t, "a\u200bb", dom.Data(field).Shadow().Text())

			l.key(input.KeyBackspace)
			assert.Equal(t, "a\x18", l.doc.Value(field))
			l.key(input.KeyBackspace)
			assert.Equal(t, "a", l.doc.Value(field), "the character itself")
		})
	}
}
