//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// computedScrollbarWidth is scrollbar-width as the computed style keeps it,
// in two flags: none, no gutter and no bars, and thin. The zero value is
// auto.
type computedScrollbarWidth struct {
	none bool
	thin bool
}

// computedGutter is scrollbar-gutter as the computed style keeps it, in two
// flags: stable, the vertical bar's room kept whether it shows, and
// both-edges beside it. The zero value is auto.
type computedGutter struct {
	stable    bool
	bothEdges bool
}

// describedScrollbarWidth is scrollbar-width described in three parts: read
// as its two flags (readScrollbarWidth), resolved as it is, stored in the
// two fields, inherited whole, discrete when it moves.
func describedScrollbarWidth() describedFlagged[computedScrollbarWidth, computedScrollbarWidth] {
	resolve := func(_ *ctx, w computedScrollbarWidth) computedScrollbarWidth { return w }

	return describedFlagged[computedScrollbarWidth, computedScrollbarWidth]{
		read:    one(readScrollbarWidth),
		resolve: resolve,
		store:   storeScrollbarWidth,
		inherit: inheritScrollbarWidth,
		anim:    anim{kind: discrete},
	}
}

// describedScrollbarGutter is scrollbar-gutter described in three parts: read
// as its two flags (readScrollbarGutter), resolved as it is, stored in the
// two fields, inherited whole, discrete when it moves.
func describedScrollbarGutter() describedFlagged[computedGutter, computedGutter] {
	resolve := func(_ *ctx, g computedGutter) computedGutter { return g }

	return describedFlagged[computedGutter, computedGutter]{
		read:    readScrollbarGutter,
		resolve: resolve,
		store:   storeGutter,
		inherit: inheritGutter,
		anim:    anim{kind: discrete},
	}
}

// scrollbarWidthProp is scrollbar-width's entry of the table, the described one.
func scrollbarWidthProp() prop {
	return describedScrollbarWidth().lateProp()
}

// scrollbarGutterProp is scrollbar-gutter's entry of the table, the described one.
func scrollbarGutterProp() prop {
	return describedScrollbarGutter().lateProp()
}

func storeScrollbarWidth(c *computed.Computed, w computedScrollbarWidth) {
	c.ScrollbarNone = w.none
	c.ScrollbarThin = w.thin
}

func inheritScrollbarWidth(dst, src *computed.Computed) {
	dst.ScrollbarNone, dst.ScrollbarThin = src.ScrollbarNone, src.ScrollbarThin
}

func storeGutter(c *computed.Computed, g computedGutter) {
	c.GutterStable = g.stable
	c.GutterBothEdges = g.bothEdges
}

func inheritGutter(dst, src *computed.Computed) {
	dst.GutterStable, dst.GutterBothEdges = src.GutterStable, src.GutterBothEdges
}
