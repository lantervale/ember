package paint //nolint:testpackage // white-box: builds box trees by hand and reads the bars' layout

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/stretchr/testify/assert"
)

// Text whose width layout rounds up is a hair wider than a box of as many ch.
func TestAnOverlayBarShowsForNoRoundingOfItsContent(t *testing.T) {
	const width, height = 54.0087, 40
	for name, c := range map[string]struct {
		over geom.Vec2
		v, h bool
	}{
		"content that fits":         {},
		"rounded up across":         {over: geom.V2(0.0069, 0)},
		"rounded up down":           {over: geom.V2(0, 0.0069)},
		"under half a pixel wider":  {over: geom.V2(0.4, 0)},
		"content that is wider":     {over: geom.V2(20, 0), h: true},
		"content that is longer":    {over: geom.V2(0, 20), v: true},
		"content larger both ways":  {over: geom.V2(20, 20), v: true, h: true},
		"wider, and rounded up too": {over: geom.V2(20, 0.0069), h: true},
	} {
		t.Run(name, func(t *testing.T) {
			b := el(0, 0, width, height, func(s *computed.Computed) {
				s.Overflow = computed.Size[computed.Overflow]{Width: computed.OverflowAuto, Height: computed.OverflowAuto}
				s.ScrollbarOverlay = true
			})
			b.Content = geom.V2(width, height).Add(c.over)

			bars := BarsOf(b, geom.Vec2{})

			assert.Equal(t, c.v, bars.V, "the bar down")
			assert.Equal(t, c.h, bars.H, "the bar across")
			assert.Equal(t, c.v, bars.VThumb != geom.Rect{}, "the thumb down")
			assert.Equal(t, c.h, bars.HThumb != geom.Rect{}, "the thumb across")
		})
	}
}
