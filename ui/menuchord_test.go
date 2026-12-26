package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/textedit"
	"github.com/lantervale/ember/ui"
)

// pressedAsTheMenuDoes holds Command a frame, as the hand does, then
// presses key and lets it go in one step, as the macOS Edit item does
// once AppKit took the key equivalent, and runs the frame that reads it.
func pressedAsTheMenuDoes(l *live, key input.Key) {
	in := l.win.Input()
	in.SetKey(input.KeyLeftSuper, true)
	l.frames(1)
	in.SetKey(key, true)
	in.SetKey(key, false)
	l.frames(1)
	in.SetKey(input.KeyLeftSuper, false)
	l.frames(2)
}

func TestAMenuChordSelectsAllInAFocusedField(t *testing.T) {
	for _, c := range []struct {
		name string
		args []ui.Arg
	}{
		{"plain", nil},
		{"heard", []ui.Arg{ui.OnKey(func() {})}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui.SetPlatform(t, textedit.Mac)
			field := html.Input(c.args...)
			l := liveDoc(t, field)
			l.doc.Focus(field)
			l.doc.SetValue(field, "hello world")
			l.doc.SetSelectionRange(field, 0, 0)
			l.frames(1)

			pressedAsTheMenuDoes(l, input.KeyA)
			from, to := l.doc.SelectionRange(field)

			assert.Equal(t, [2]int{0, 11}, [2]int{from, to}, "Cmd+A from the Edit menu selects all at the first press")

			pressedAsTheMenuDoes(l, input.KeyC)

			assert.Equal(t, "hello world", l.win.Clipboard(), "Cmd+C from the Edit menu copies at the first press")
		})
	}
}
