package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
	"github.com/stretchr/testify/assert"
)

func TestANinePatchSamplesEachSliceWithinItself(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	r := newRecorder()
	(&painter{s: r}).ninePatch(geom.Rect{X: 10, Y: 10, W: 200, H: 60}, tex,
		computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8},
		computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8}, [2]computed.ImageRepeat{}, color.White, true)
	slices := [4]float32{0, 8, 16, 24}
	within := func(a, b float32) bool {
		for i := range 3 {
			lo, hi := (slices[i]+0.5)/24, (slices[i+1]-0.5)/24
			if a >= lo-1e-6 && b <= hi+1e-6 {
				return true
			}
		}
		return false
	}
	area := float32(0)
	for _, o := range r.of("image") {
		area += o.Rect.W * o.Rect.H
		assert.True(t, within(o.UV.X, o.UV.X+o.UV.W),
			"u %v..%v within one slice, half a texel in from its edges", o.UV.X*24, (o.UV.X+o.UV.W)*24)
		assert.True(t, within(o.UV.Y, o.UV.Y+o.UV.H), "v %v..%v within one slice", o.UV.Y*24, (o.UV.Y+o.UV.H)*24)
	}
	assert.InDelta(t, 200*60, area, 1e-2, "covering the box once")
}

func TestANinePatchSliceMapsItsMiddleLinearly(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	r := newRecorder()
	(&painter{s: r}).ninePatch(geom.Rect{W: 200, H: 60}, tex,
		computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8},
		computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8}, [2]computed.ImageRepeat{}, color.White, true)
	for _, o := range r.of("image") {
		if o.Rect.X > 8 && o.Rect.X+o.Rect.W < 192 && o.Rect.Y > 8 && o.Rect.Y+o.Rect.H < 52 {
			assert.InDelta(t, 7.0/(184-184.0/8), o.UV.W*24/o.Rect.W, 1e-4,
				"the centre's middle: 7 texels over what is left of 184 points after half a texel each end")
		}
	}
}

func TestTilesLayASliceByEachRepeat(t *testing.T) {
	cases := []struct {
		repeat computed.ImageRepeat
		want   [][2]float32
		cut    bool
	}{
		{computed.RepeatStretch, [][2]float32{{0, 25}}, false},
		// One copy centred on 12.5, then whole copies out to both ends.
		{computed.RepeatTile, [][2]float32{{-2.5, 7.5}, {7.5, 17.5}, {17.5, 27.5}}, true},
		// 2.5 copies round half away from zero, as Blink's roundf does.
		{computed.RepeatRound, [][2]float32{{0, 25.0 / 3}, {25.0 / 3, 50.0 / 3}, {50.0 / 3, 25}}, false},
		{computed.RepeatSpace, [][2]float32{{5.0 / 3, 35.0 / 3}, {40.0 / 3, 70.0 / 3}}, false},
	}
	for _, c := range cases {
		got, cut := tiles(0, 25, 10, c.repeat, nil)
		assert.Equal(t, c.cut, cut, "repeat %d cut", c.repeat)
		assert.Len(t, got, len(c.want), "repeat %d", c.repeat)
		for k := range min(len(got), len(c.want)) {
			assert.InDelta(t, c.want[k][0], got[k][0], 1e-4, "repeat %d copy %d", c.repeat, k)
			assert.InDelta(t, c.want[k][1], got[k][1], 1e-4, "repeat %d copy %d", c.repeat, k)
		}
	}
	none, _ := tiles(0, 5, 10, computed.RepeatSpace, nil)
	assert.Empty(t, none, "space draws nothing where one copy won't fit")
	one, _ := tiles(0, 4, 10, computed.RepeatRound, nil)
	assert.Equal(t, [][2]float32{{0, 4}}, one, "round keeps at least one copy")
}

func TestANinePatchTilesItsEdgesAndCentreByRepeat(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	r := newRecorder()
	box := geom.Rect{W: 46, H: 30}
	eight := computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8}
	(&painter{s: r}).ninePatch(box, tex, eight, eight, [2]computed.ImageRepeat{computed.RepeatTile, computed.RepeatRound},
		color.White, true)
	top := 0
	for _, o := range r.of("image") {
		if o.Rect.Y >= 8 || o.Rect.X+o.Rect.W <= 8 || o.Rect.X >= 38 {
			continue
		}
		// The top edge: 30 points of 8-point copies, centred: cut at both ends.
		top++
		assert.Equal(t, geom.Rect{X: 8, Y: 0, W: 30, H: 8}, o.Clip, "copies cut by the edge's ends")
	}
	assert.Positive(t, top)
	sum := float32(0)
	for _, o := range r.of("image") {
		// The left edge's first span across, once per span down.
		if o.Rect.X == 0 && o.Rect.Y >= 8 && o.Rect.Y < 22 {
			sum += o.Rect.H
		}
	}
	assert.InDelta(t, 14, sum, 1e-3, "the left edge rounds: whole copies fill its 14 points exactly")
}

func TestBorderImageWidthsFollowTheBorderUnlessSetAndShrinkToFit(t *testing.T) {
	box := geom.Rect{W: 100, H: 40}
	slice := computed.Sides[float32]{Top: 6, Right: 16, Bottom: 6, Left: 16}
	border := computed.Sides[float32]{Top: 2, Right: 4, Bottom: 0, Left: 8}
	times := func(v float32) computed.ImageWidth { return computed.ImageWidth{Kind: computed.WidthTimes, V: v} }
	px := func(v float32) computed.ImageWidth { return computed.ImageWidth{Kind: computed.WidthLength, V: v} }
	pct := computed.ImageWidth{Kind: computed.WidthPercent, V: 25}
	auto := computed.ImageWidth{Kind: computed.WidthAuto}
	for _, c := range []struct {
		name string
		w    computed.Sides[computed.ImageWidth]
		want computed.Sides[float32]
	}{
		{"1 is the border's widths", computed.Sides[computed.ImageWidth]{Top: times(1), Right: times(1), Bottom: times(1),
			Left: times(1)}, border},
		{"a number times it, a length, a share of the box, auto the slice",
			computed.Sides[computed.ImageWidth]{Top: times(3), Right: px(12), Bottom: pct, Left: auto},
			computed.Sides[float32]{Top: 6, Right: 12, Bottom: 10, Left: 16}},
		{"a length and a share of the box together",
			computed.Sides[computed.ImageWidth]{Top: times(1), Right: computed.ImageWidth{Kind: computed.WidthMixed, V: 4,
				Pct: 10},
				Bottom: times(1), Left: computed.ImageWidth{Kind: computed.WidthMixed, V: -2, Pct: 10}},
			computed.Sides[float32]{Top: 2, Right: 14, Bottom: 0, Left: 8}},
		{"opposite sides that overlap all shrink by one factor",
			computed.Sides[computed.ImageWidth]{Top: px(30), Right: px(10), Bottom: px(50), Left: px(10)},
			computed.Sides[float32]{Top: 15, Right: 5, Bottom: 25, Left: 5}},
	} {
		assert.Equal(t, c.want, imageWidths(box, c.w, border, slice), c.name)
	}
}

func TestABorderImageWithNoTopOrBottomStretchesItsMiddleBandOverTheBox(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 40, 16)))
	r := newRecorder()
	box := geom.Rect{W: 100, H: 4}
	(&painter{s: r}).ninePatch(box, tex, computed.Sides[float32]{Top: 6, Right: 16, Bottom: 6, Left: 16},
		computed.Sides[float32]{Right: 16, Left: 16}, [2]computed.ImageRepeat{}, color.White, true)
	area := float32(0)
	for _, o := range r.of("image") {
		area += o.Rect.W * o.Rect.H
		assert.True(t, o.Rect.Y >= 0 && o.Rect.Y+o.Rect.H <= 4+1e-4, "within the box: %v", o.Rect)
		v0, v1 := o.UV.Y*16, (o.UV.Y+o.UV.H)*16
		assert.True(t, v0 >= 6 && v1 <= 10, "sampled from the middle band, rows 6–9: %v..%v", v0, v1)
	}
	assert.InDelta(t, 100*4, area, 1e-2, "the band covers the box once, Chrome's way")
}

func TestATiledEdgeDrawnThickerTilesLongerCopies(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	r := newRecorder()
	eight := computed.Sides[float32]{Top: 8, Right: 8, Bottom: 8, Left: 8}
	sixteen := computed.Sides[float32]{Top: 16, Right: 16, Bottom: 16, Left: 16}
	(&painter{s: r}).ninePatch(geom.Rect{W: 96, H: 48}, tex, eight, sixteen,
		[2]computed.ImageRepeat{computed.RepeatTile, computed.RepeatStretch}, color.White, true)
	var starts []float32
	for _, o := range r.of("image") {
		if o.Rect.Y == 0 && o.Rect.X >= 16 && o.Rect.X < 80 && o.UV.W == 0 && o.UV.X < 12.0/24 {
			starts = append(starts, o.Rect.X)
		}
	}
	assert.Equal(t, []float32{24, 40, 56, 72}, starts,
		"the top edge's 8-texel copies drawn 16 long, twice its slice, centred on it")
}

func TestABorderImageOfTwoPixelsAPointIsCutInItsOwnPoints(t *testing.T) {
	tex := twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	p := &painter{
		s:     newRecorder(),
		image: func(string) *twod.Texture { return tex },
	}
	img := computed.Image{
		Source:  "frame.png",
		Density: 2,
	}

	found, pixels := p.borderImage(img, computed.Bare(), geom.Rect{W: 100, H: 100})

	assert.Equal(t, tex, found)
	assert.InDelta(t, 2, pixels, 0, "a slice of 4 is 8 pixels of an image-set()'s 2x picture")
}
