package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/computed"
)

func crossFaded(s *computed.Computed) {
	s.BackgroundImages = []computed.Image{{Fades: []computed.Fade{
		{Color: red, Colored: true, Share: 0.5, Shared: true},
		{Color: blue, Colored: true, Share: 0.5, Shared: true},
	}}}
}

func TestACrossFadeSumsItsPicturesEachAtItsShare(t *testing.T) {
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, crossFaded))))

	summed := fmt.Sprintf("mix(%v)", twod.Mix(computed.BlendPlusLighter))
	assert.Equal(t, "begin, end 0, begin, show(), begin, end 0, "+summed+", end 0, show()", r.steps(),
		"the second picture added to the first, plus-lighter, in a picture of their own (a fill is no step)")
	fills := gradientsDrawn(r.ops)
	require.Len(t, fills, 2, "each colour a picture of one colour, tiled as the layer is")
	assert.InDelta(t, 0.5, fills[0].Color.A, 1e-6, "the first picture at its share")
	assert.InDelta(t, 0.5, fills[1].Color.A, 1e-6, "the second picture at its share")
}

func TestACrossFadeOnAPlainSurfaceDrawsItsPicturesOverOneAnother(t *testing.T) {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, crossFaded))))

	fills := gradientsDrawn(r.ops)
	require.Len(t, fills, 2)
	assert.InDelta(t, 0.5, fills[1].Color.A, 1e-6)
}

// gradientsDrawn are the gradient draws among ops, in order: a picture of
// one colour draws as one.
func gradientsDrawn(ops []op) []op {
	var out []op
	for _, o := range ops {
		if o.Kind == "gradient" {
			out = append(out, o)
		}
	}
	return out
}
