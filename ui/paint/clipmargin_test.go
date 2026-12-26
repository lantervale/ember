package paint //nolint:testpackage // builds box trees with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

func TestAClipMarginWidensAnOverflowClip(t *testing.T) {
	for _, c := range []struct {
		name     string
		overflow computed.Overflow
		margin   computed.ClipMargin
		at       geom.Vec2
		inside   bool
	}{
		{"in the margin", computed.Clip, computed.ClipMargin{Px: 20}, geom.V2(135, 40), true},
		{"past the margin", computed.Clip, computed.ClipMargin{Px: 20}, geom.V2(145, 40), false},
		{"in a margin below zero", computed.Clip, computed.ClipMargin{Px: -20}, geom.V2(95, 60), true},
		{"past a margin below zero", computed.Clip, computed.ClipMargin{Px: -20}, geom.V2(105, 60), false},
		{"hidden takes no margin", computed.Hidden, computed.ClipMargin{Px: 20}, geom.V2(125, 40), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			child := el(0, 0, 200, 50, bg(color.Black))
			clipped := el(20, 20, 100, 100, func(s *computed.Computed) {
				s.Overflow = computed.Size[computed.Overflow]{Width: c.overflow, Height: c.overflow}
				s.ClipMargin = c.margin
			}, child)
			root := el(0, 0, 400, 300, nil, clipped)

			hit := HitTest(tree(root), c.at)

			assert.Equal(t, c.inside, hit == child)
		})
	}
}
