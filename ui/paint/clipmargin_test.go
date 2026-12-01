package paint //nolint:testpackage // builds box trees with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/style"
)

func TestAClipMarginWidensAnOverflowClip(t *testing.T) {
	for _, c := range []struct {
		name     string
		overflow style.Overflow
		margin   style.ClipMargin
		at       geom.Vec2
		inside   bool
	}{
		{"in the margin", style.Clip, style.ClipMargin{Px: 20}, geom.V2(135, 40), true},
		{"past the margin", style.Clip, style.ClipMargin{Px: 20}, geom.V2(145, 40), false},
		{"hidden takes no margin", style.Hidden, style.ClipMargin{Px: 20}, geom.V2(125, 40), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			child := el(0, 0, 200, 50, bg(color.Black))
			clipped := el(20, 20, 100, 100, func(s *style.Computed) {
				s.Overflow = style.Size[style.Overflow]{Width: c.overflow, Height: c.overflow}
				s.ClipMargin = c.margin
			}, child)
			root := el(0, 0, 400, 300, nil, clipped)

			hit := HitTest(tree(root), c.at)

			assert.Equal(t, c.inside, hit == child)
		})
	}
}
