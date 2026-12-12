package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/style"
)

func crossFaded(s *style.Computed) {
	s.BackgroundImages = []style.Image{{Fades: []style.Fade{
		{Color: red, Colored: true, Share: 0.5, Shared: true},
		{Color: blue, Colored: true, Share: 0.5, Shared: true},
	}}}
}

func TestACrossFadeSumsItsPicturesEachAtItsShare(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, crossFaded))))

	summed := fmt.Sprintf("mix(%v)", twod.Mix(style.BlendPlusLighter))
	assert.Equal(t, "begin, rect, end 0, begin, show(), begin, rect, end 0, "+summed+", end 0, show()", r.steps(),
		"the second picture added to the first, plus-lighter, in a picture of their own")
	rects := ofKind(r.ops, "rect")
	require.Len(t, rects, 2)
	assert.InDelta(t, 0.5, rects[0].Color.A, 1e-6, "the first picture at its share")
	assert.InDelta(t, 0.5, rects[1].Color.A, 1e-6, "the second picture at its share")
}

func TestACrossFadeOnAPlainSurfaceDrawsItsPicturesOverOneAnother(t *testing.T) {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, crossFaded))))

	rects := ofKind(r.ops, "rect")
	require.Len(t, rects, 2)
	assert.InDelta(t, 0.5, rects[1].Color.A, 1e-6)
}

// ofKind is the ops of one kind, in order.
func ofKind(ops []op, kind string) []op {
	var out []op
	for _, o := range ops {
		if o.Kind == kind {
			out = append(out, o)
		}
	}
	return out
}
