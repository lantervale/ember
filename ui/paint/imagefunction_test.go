package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestAPictureThatIsMissingDrawsItsFallbackColour(t *testing.T) {
	r := newRecorder()
	withFallback := func(s *style.Computed) {
		s.BackgroundImages = []style.Image{{Source: "missing.png", Fallback: style.Solid(blue)}}
	}
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, withFallback))))

	assert.Len(t, gradientsDrawn(r.ops), 1, "the fallback drawn as a gradient of one colour")
}

func TestAnImageOfAColourTilesAtItsBackgroundSize(t *testing.T) {
	r := newRecorder()
	tiled := func(s *style.Computed) {
		s.BackgroundImages = []style.Image{{Gradient: style.Solid(blue)}}
		s.BackgroundSizes = []style.BackgroundSize{{Width: style.Px(50), Height: style.Px(50)}}
	}
	Paint(r, tree(el(0, 0, 400, 300, nil, el(10, 10, 100, 100, tiled))))

	assert.Len(t, gradientsDrawn(r.ops), 4, "a 2 by 2 grid of tiles")
}
