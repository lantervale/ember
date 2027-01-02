package paint //nolint:testpackage // white-box: what a clip cuts along one axis

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAClipCutsAlikeWhatMovesWithItOrStaysInside(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		drawn, clip carried
		want        bool
	}{
		"both moved, cut alike": {
			drawn: carried{was: extent{0, 50}, now: extent{-30, 20}},
			clip:  carried{was: extent{10, 90}, now: extent{-20, 60}},
			want:  true,
		},
		"both moved, the clip longer": {
			drawn: carried{was: extent{0, 50}, now: extent{-30, 20}},
			clip:  carried{was: extent{10, 40}, now: extent{-20, 60}},
			want:  false,
		},
		"inside before and after": {
			drawn: carried{was: extent{20, 50}, now: extent{20, 50}},
			clip:  carried{was: extent{0, 300}, now: extent{-30, 270}},
			want:  true,
		},
		"cut before": {
			drawn: carried{was: extent{0, 50}, now: extent{0, 50}},
			clip:  carried{was: extent{10, 300}, now: extent{-20, 270}},
			want:  false,
		},
		"cut after": {
			drawn: carried{was: extent{0, 50}, now: extent{0, 50}},
			clip:  carried{was: extent{-100, 70}, now: extent{-130, 40}},
			want:  false,
		},
	} {
		assert.Equal(t, c.want, c.drawn.cutAlike(c.clip), name)
	}
}
