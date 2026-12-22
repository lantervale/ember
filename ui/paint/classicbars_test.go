package paint //nolint:testpackage // white-box: builds box trees by hand and reads the bars' layout

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gutteredBox is a 200×120 scroller of 400×400 points of content, laid out
// with Chrome's classic 15-point gutters, as a Document lays out a box
// that overflows both ways.
func gutteredBox(dark bool) *box.Box {
	b := el(0, 0, 200, 120, func(s *computed.Computed) {
		s.Overflow = computed.Size[computed.Overflow]{Width: computed.OverflowAuto, Height: computed.OverflowAuto}
		s.Dark = dark
	})
	b.Node = dom.NewElement(dom.Div)
	b.Content, b.Scrollbar = geom.V2(400, 400), geom.V2(15, 15)
	return b
}

// opsIn are the ops of r of kind whose colour is c.
func opsIn(r *recorder, kind string, c color.Color) []op {
	var found []op
	for _, o := range r.of(kind) {
		if o.Color == c {
			found = append(found, o)
		}
	}
	return found
}

func TestAClassicBarWithNoScrollbarColorIsDrawnAsChromes(t *testing.T) {
	r := paintOne(gutteredBox(false))

	track := opsIn(r, "rect", lightBars.track)
	require.Len(t, track, 3, "both bars and the corner")
	assert.Equal(t, geom.Rect{X: 185, W: 15, H: 105}, track[0].Rect)
	assert.Equal(t, geom.Rect{Y: 105, W: 185, H: 15}, track[1].Rect)
	assert.Equal(t, geom.Rect{X: 185, Y: 105, W: 15, H: 15}, track[2].Rect)
	inner := opsIn(r, "rect", lightBars.inner)
	require.Len(t, inner, 2, "a line along each bar's side by the content, none in the corner")
	assert.Equal(t, geom.Rect{X: 185, W: 1, H: 105}, inner[0].Rect)
	assert.Equal(t, geom.Rect{Y: 105, W: 185, H: 1}, inner[1].Rect)
	outer := opsIn(r, "rect", lightBars.outer)
	require.Len(t, outer, 2, "a line along each bar's outer side, through the corner")
	assert.Equal(t, geom.Rect{X: 199, W: 1, H: 120}, outer[0].Rect)
	assert.Equal(t, geom.Rect{Y: 119, W: 200, H: 1}, outer[1].Rect)
	thumbs := opsIn(r, "round", lightBars.thumb)
	require.Len(t, thumbs, 2)
	assert.Equal(t, geom.Rect{X: 189, Y: 3, W: 8, H: 22}, thumbs[0].Rect,
		"8 wide, 4 in from the content's side; 28 long on the bar's 105, 3 in at each end")
	assert.Equal(t, geom.Rect{X: 3, Y: 109, W: 80, H: 8}, thumbs[1].Rect, "86 long on the bar's 185")
	assert.Equal(t, float32(4), thumbs[0].Radius, "round ends")
}

func TestAClassicBarInADarkSchemeIsDrawnInChromesDarkColours(t *testing.T) {
	r := paintOne(gutteredBox(true))

	assert.Len(t, opsIn(r, "rect", darkBars.track), 3)
	assert.Len(t, opsIn(r, "rect", darkBars.inner), 2)
	assert.Len(t, opsIn(r, "rect", darkBars.outer), 2)
	assert.Len(t, opsIn(r, "round", darkBars.thumb), 2)
	assert.Empty(t, opsIn(r, "rect", lightBars.track))
}

func TestAClassicThumbUnderThePointerOrPressedIsDrawnDarker(t *testing.T) {
	b := gutteredBox(false)
	dom.Data(b.Node).BarHover = computed.BarThumb

	r := paintOne(b)

	assert.Len(t, opsIn(r, "round", lightBars.active), 1, "the vertical thumb, which the pointer is on")
	assert.Len(t, opsIn(r, "round", lightBars.thumb), 1, "the horizontal one at rest")

	dom.Data(b.Node).BarHover = computed.NoBarPart
	dom.Data(b.Node).BarPressed = computed.BarThumb | computed.BarHorizontal
	r = paintOne(b)
	thumbs := opsIn(r, "round", lightBars.active)
	require.Len(t, thumbs, 1)
	assert.Equal(t, float32(8), thumbs[0].Rect.H, "the horizontal thumb, pressed")
}

func TestAClassicBarTellsThePartUnderThePointer(t *testing.T) {
	l := BarsOf(gutteredBox(false), geom.Vec2{})

	assert.Equal(t, computed.BarThumb, l.PartAt(geom.V2(186, 10)), "the thumb across the bar's whole width")
	assert.Equal(t, computed.BarForwardTrack, l.PartAt(geom.V2(192, 80)))
	assert.Equal(t, computed.BarThumb|computed.BarHorizontal, l.PartAt(geom.V2(40, 112)))
	assert.Equal(t, computed.NoBarPart, l.PartAt(geom.V2(100, 60)), "the content")
}

func TestAClassicBarWithScrollbarColorKeepsItsColours(t *testing.T) {
	b := gutteredBox(false)
	b.Style.ScrollbarColored = true
	b.Style.ScrollbarThumb, b.Style.ScrollbarTrack = red, blue

	r := paintOne(b)

	assert.Empty(t, opsIn(r, "rect", lightBars.track))
	assert.NotEmpty(t, opsIn(r, "round", red))
}
