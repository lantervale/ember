package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/media"
)

func TestTheEnvironmentAnswersItsVariablesInPixels(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank(), env: &measures{}}
	x.env.titleBar = media.TitleBarArea{X: 78, Y: 0, Width: 500.5, Height: 28}
	x.env.safe = media.SafeArea{Top: 59, Bottom: 34, Keyboard: 336}

	for name, want := range map[string]float32{
		"safe-area-inset-top":    59,
		"safe-area-inset-right":  0,
		"safe-area-inset-bottom": 34,
		"safe-area-inset-left":   0,
		"keyboard-inset-height":  336,
		"keyboard-inset-top":     0,
		"titlebar-area-x":        78,
		"titlebar-area-y":        0,
		"titlebar-area-width":    500.5,
		"titlebar-area-height":   28,
	} {
		pixels, defined := x.Environment(name)

		assert.True(t, defined, name)
		assert.Equal(t, want, pixels, "%s, in the type the language reads pixels in", name)
	}
	for _, name := range []string{
		"titlebar-area-depth",
		"Safe-Area-Inset-Top",
		"safe-area-inset-middle",
		"viewport-segment-width",
	} {
		_, defined := x.Environment(name)

		assert.False(t, defined, name)
	}
}

func TestATitleBarNotDrawnHasNoArea(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank(), env: &measures{}}

	_, defined := x.Environment("titlebar-area-height")

	assert.False(t, defined, "env(titlebar-area-height) with no title bar area")
	assert.True(t, x.env.titleBarRead, "the title bar was asked about: it is noted")
	assert.True(t, x.late.unshared, "and the settled value is kept for no other element")
}
