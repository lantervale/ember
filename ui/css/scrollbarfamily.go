//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// describedScrollbarWidth is scrollbar-width described in three parts: read
// as its two flags (readScrollbarWidth), resolved as it is, stored in the
// two fields, inherited whole, discrete when it moves.
func describedScrollbarWidth() describedFlagged[values.ScrollbarWidth, values.ScrollbarWidth] {
	resolve := func(_ *ctx, w values.ScrollbarWidth) values.ScrollbarWidth { return w }

	return describedFlagged[values.ScrollbarWidth, values.ScrollbarWidth]{
		resolve: resolve,
		store:   storeScrollbarWidth,
		inherit: inheritScrollbarWidth,
		anim:    anim{kind: discrete},
	}
}

// describedScrollbarGutter is scrollbar-gutter described in three parts: read
// as its two flags (readScrollbarGutter), resolved as it is, stored in the
// two fields, inherited whole, discrete when it moves.
func describedScrollbarGutter() describedFlagged[values.Gutter, values.Gutter] {
	resolve := func(_ *ctx, g values.Gutter) values.Gutter { return g }

	return describedFlagged[values.Gutter, values.Gutter]{
		resolve: resolve,
		store:   storeGutter,
		inherit: inheritGutter,
		anim:    anim{kind: discrete},
	}
}

func storeScrollbarWidth(c *computed.Computed, w values.ScrollbarWidth) {
	c.ScrollbarNone = w.None
	c.ScrollbarThin = w.Thin
}

func inheritScrollbarWidth(dst, src *computed.Computed) {
	dst.ScrollbarNone, dst.ScrollbarThin = src.ScrollbarNone, src.ScrollbarThin
}

func storeGutter(c *computed.Computed, g values.Gutter) {
	c.GutterStable = g.Stable
	c.GutterBothEdges = g.BothEdges
}

func inheritGutter(dst, src *computed.Computed) {
	dst.GutterStable, dst.GutterBothEdges = src.GutterStable, src.GutterBothEdges
}
