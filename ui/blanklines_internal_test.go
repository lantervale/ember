package ui

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
)

// TestAPressOnABlankLinePutsTheCaretThere presses on each line of text areas that hold
// blank ones.
func TestAPressOnABlankLinePutsTheCaretThere(t *testing.T) {
	const line = 20

	texts := map[string]string{
		"blank lines alone":      "\n\n\n",
		"blank lines, then text": "\n\nab",
		"text, then blank lines": "ab\n\n\n",
	}
	for name, text := range texts {
		t.Run(name, func(t *testing.T) {
			field := Textarea(Text(text))
			SetStyled(
				field,
				style.LineHeight(style.LineHeightOf(style.Px(line))),
				style.Padding(style.Px(0)),
				style.BorderWidth(style.Px(0)),
				style.Height(style.Px(200)),
			)
			d, w, in := typed(t, field)
			shown := textOf(d.machine(field))

			for i := range shown.Layout.Lines() {
				at := geom.V2(d.BorderBox(field).X+5, d.BorderBox(field).Y+float32(i*line+line/2))
				in.SetMouse(at)
				w.RunFrames(60)
				in.SetMouseButton(input.MouseLeft, true)
				w.RunFrames(1)
				in.SetMouseButton(input.MouseLeft, false)
				w.RunFrames(1)

				assert.Equal(t, i, shown.Layout.Line(shown.Editor.Caret()), "a press on line %d", i)
				caret := d.lettersCaret(d.tree.Of[field], shown.Layout, shown.Editor.Caret())
				assert.InDelta(t, i*line+line/2, caret.Center().Y, 2, "the caret on line %d", i)
			}
		})
	}
}
