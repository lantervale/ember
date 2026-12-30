package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

func TestAColourLaidOnOneOfItsOpacityKeepsIt(t *testing.T) {
	t.Parallel()
	of := func(red, alpha float32) color.Color {
		c := color.FromSRGB([3]float32{red, 0, 0})
		c.A = alpha

		return c
	}
	add, replace := end(computed.ComposeAdd), end(computed.ComposeReplace)

	for name, c := range map[string]struct {
		under, from, to color.Color
		how             composite
		red, alpha      float32
	}{
		"one opacity":              {of(0.25, 0.5), of(0.5, 0.5), of(0.5, 0.5), composite{add, add}, 0.75, 0.5},
		"one opacity, half laid":   {of(0.25, 0.5), of(0.5, 0.5), of(0.5, 0.5), composite{add, replace}, 0.625, 0.5},
		"another opacity":          {of(0.25, 0.25), of(0.5, 0.5), of(0.5, 0.5), composite{add, add}, 0.4167, 0.75},
		"another at one end":       {of(0.4, 0.5), of(0.4, 0.5), of(0.4, 0.25), composite{add, add}, 0.4, 0.875},
		"a keyframe left out":      {of(0.4, 0.5), color.Color{}, of(0.4, 0.5), composite{implicit, add}, 0.4, 0.75},
		"nothing of what is under": {of(0.4, 0.5), of(0.2, 0.5), of(0.6, 0.5), composite{replace, replace}, 0.4, 0.5},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := layeredColor(c.under, c.from, c.to, 0.5, c.how)

			assert.InDelta(t, c.red, wholeSRGB(got)[0], 1e-3)
			assert.InDelta(t, c.alpha, got.A, 1e-6)
		})
	}
}
