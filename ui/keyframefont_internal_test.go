package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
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

			assert.InDelta(t, c.want, moved.Box().W, 0.01)
		})
	}
}
