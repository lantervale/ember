package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// TestTheCaretIsDrawnAsTallAsTheLetters gives fields lines far taller than their letters:
// the caret drawn, and the one an input method is told of, are the letters' height, in the
// middle of the line.
func TestTheCaretIsDrawnAsTallAsTheLetters(t *testing.T) {
	const line = 80

	cases := map[string]*Node{
		"an input":           Input(Value("ab")),
		"an empty input":     Input(),
		"a text area":        Textarea(Text("ab")),
		"an empty text area": Textarea(),
	}
	for name, field := range cases {
		t.Run(name, func(t *testing.T) {
			SetStyled(
				field,
				style.LineHeight(style.LineHeightOf(style.Px(line))),
				style.CaretColor(style.Hex("#ff0000")),
				style.Padding(style.Px(0)),
				style.BorderWidth(style.Px(0)),
			)
			d, w, in := typed(t, field)
			w.RunFrames(2)

			metrics := d.fonts.Metrics(d.tree.Of[field].Style.Font)
			letters := metrics.Ascent + metrics.Descent
			require.Less(t, letters, float32(line/2))

			drawn := redBar(t, w)
			assert.InDelta(t, letters, drawn.H, 1)
			assert.InDelta(t, d.BorderBox(field).Y+line/2, drawn.Center().Y, 2, "in the middle of its line")

			told, writing := inputfeed.Of(in).TextCaret()
			require.True(t, writing)
			assert.InDelta(t, drawn.Y, told.Y, 1, "told where it is drawn")
			assert.InDelta(t, drawn.H, told.H, 1)
		})
	}
}

// redBar is what the frame draws in red.
func redBar(t *testing.T, w *world.World) geom.Rect {
	t.Helper()

	red := color.Hex("#ff0000")
	var least, most geom.Vec2
	found := false
	for _, v := range draw.FrontFor(w, wm.Primary(w)).Flat().Vertices {
		if v.Color != red {
			continue
		}
		if !found {
			least, most = v.Pos, v.Pos
			found = true
		}
		least = geom.V2(min(least.X, v.Pos.X), min(least.Y, v.Pos.Y))
		most = geom.V2(max(most.X, v.Pos.X), max(most.Y, v.Pos.Y))
	}
	require.True(t, found, "the caret is drawn")

	return geom.Rect{
		X: least.X,
		Y: least.Y,
		W: most.X - least.X,
		H: most.Y - least.Y,
	}
}
