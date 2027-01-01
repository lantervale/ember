package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
)

// TestAnEmOfAKeyframeIsOfTheFontShown moves a font from 10px to 20px and a width from 10em
// to 20em: halfway it is 15em of 15px, and with no first keyframe it starts from the
// element's own width, in the font it has without the animation.
func TestAnEmOfAKeyframeIsOfTheFontShown(t *testing.T) {
	for name, c := range map[string]struct {
		frames string
		want   float32
	}{
		"both keyframes": {"from { font-size: 10px; width: 10em; } to { font-size: 20px; width: 20em; }", 15 * 15},
		"the last alone": {"from { font-size: 10px; } to { font-size: 20px; width: 20em; }", (3*4 + 20*15) / 2},
	} {
		t.Run(name, func(t *testing.T) {
			moved := Div(Class("moved"))
			d := usualDocument(sheetText(`
				@keyframes moves { ` + c.frames + ` }
				.moved { font-size: 4px; width: 3em; animation: moves 10s -5s linear paused; }
			`))
			d.Body().Append(moved)
			win := platform.NewWindow(platform.Size(600, 200))
			win.Add(d)

			ember.New().AddEntities(win).RunFrames(2)

			assert.InDelta(t, c.want, d.BorderBox(moved).W, 0.01)
		})
	}
}

// TestAMixInAKeyframeThatMovesTheFontHasBoth has a keyframe set the font and a shadow in em, of
// a colour mixed with one that fades above it: the shadow is as long as the font shown says,
// and of the colour shown.
func TestAMixInAKeyframeThatMovesTheFontHasBoth(t *testing.T) {
	glows := P(Text("glows"))
	d := usualDocument(sheetText(`
		@keyframes fades { from, to { color: rgb(0, 0, 200); } }
		@keyframes glows {
			from, to { font-size: 2em; box-shadow: 1em 1em color-mix(in srgb, currentcolor, rgb(200, 0, 0)); }
		}
		div { font-size: 10px; color: rgb(0, 200, 0); animation: fades 1s -0.5s paused; }
		p { animation: glows 1s -0.5s paused; }
	`))
	d.Body().Append(Div(glows))
	win := platform.NewWindow(platform.Size(600, 200))
	win.Add(d)

	ember.New().AddEntities(win).RunFrames(2)

	shadows := dom.Data(glows).Shown.Shadows
	require.Len(t, shadows, 1)
	assert.InDelta(t, 20, shadows[0].X, 0.01, "an em of the font shown")
	want := color.RGB8(100, 0, 100)
	assert.InDelta(t, want.R, shadows[0].Color.R, 0.01, "half of the red")
	assert.InDelta(t, want.B, shadows[0].Color.B, 0.01, "half of the blue shown")
	assert.Zero(t, shadows[0].Color.G, "none of the green the element would have")
}
