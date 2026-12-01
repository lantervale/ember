package paint

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

// gripLines are the strokes of the grip drawn in the corner r on a
// display of one device pixel a point.
func gripLines(r geom.Rect) []op {
	rec := newRecorder()
	p := &painter{
		s:     rec,
		base:  geom.Identity2D(),
		scale: 1,
	}

	p.grip(r, false, 1)

	return rec.ops
}

func TestTheGripStandsOnTheCornersDevicePixels(t *testing.T) {
	fractional := gripLines(geom.Rect{X: 79.9, Y: 192.9, W: 15, H: 15})
	whole := gripLines(geom.Rect{X: 80, Y: 193, W: 15, H: 15})

	if len(fractional) != len(whole) {
		t.Fatalf("%d strokes beside %d", len(fractional), len(whole))
	}
	for i := range whole {
		if fractional[i].At != whole[i].At || fractional[i].Rect != whole[i].Rect {
			t.Errorf("stroke %d from %v to %v, want from %v to %v as in the corner on whole pixels",
				i, fractional[i].At, fractional[i].Rect, whole[i].At, whole[i].Rect)
		}
	}
}
