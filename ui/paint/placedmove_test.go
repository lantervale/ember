package paint //nolint:testpackage // white-box: placedMove

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// A part whose turned ancestor stands where it stood is drawn under the very transform of
// its paint: a clip met in that one is only told by it.
func TestAPartThatDidNotMoveIsNotMovedByRounding(t *testing.T) {
	const page = 640
	for degrees := range 90 {
		turned := func(s *computed.Computed) {
			angle := float32(degrees) * geom.Pi / 180
			s.Transform = []computed.TransformOp{{Kind: computed.Rotate, A: [6]float32{angle}}}
		}
		held := el(10, 40, 50, 30, nil)
		holder := el(8, 8, 624, 20, turned, held)
		el(0, 0, page, page, nil, holder)

		p := &painter{base: geom.Identity2D(), placing: true, scale: 1}
		part := livePart{
			e:  entry{b: held, at: At(held, 1)},
			xf: holder.Style.TransformAt(At(holder, 1), holder.Size),
		}

		assert.Equal(t, part.xf, p.outerNow(part), "turned by %d degrees", degrees)
		assert.Equal(t, geom.Vec2{}, p.placedMove(part), "turned by %d degrees", degrees)
	}
}
