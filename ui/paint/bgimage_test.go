package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"image"
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// arrow is a 10×6 picture, like the select's.
//
//nolint:gochecknoglobals // the tests' fixed values; Go has no constant colours or pictures
var arrow = twod.NewTexture(image.NewRGBA(image.Rect(0, 0, 10, 6)))

func pictures(b *box.Box) *recorder {
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b)), Images(func(string) *twod.Texture { return arrow }))
	return r
}

func withImage(w, h float32, edit func(s *computed.Computed, l *computed.BackgroundLayer)) *box.Box {
	return el(10, 10, w, h, func(s *computed.Computed) {
		l := computed.BackgroundLayer{Image: computed.Image{Source: "arrow"}, Repeat: computed.NoRepeat,
			Position: computed.TopLeft}
		if edit != nil {
			edit(s, &l)
		}
		stacked(s, l)
	})
}

// stacked gives s's background these layers, the first on top.
func stacked(s *computed.Computed, layers ...computed.BackgroundLayer) {
	s.BackgroundImages, s.BackgroundSizes, s.BackgroundRepeats = nil, nil, nil
	s.BackgroundPositionsX, s.BackgroundPositionsY = nil, nil
	s.BackgroundAttachments, s.BackgroundOrigins, s.BackgroundClips = nil, nil, nil
	for _, l := range layers {
		s.BackgroundImages = append(s.BackgroundImages, l.Image)
		s.BackgroundSizes = append(s.BackgroundSizes, l.Size)
		s.BackgroundRepeats = append(s.BackgroundRepeats, l.Repeat)
		s.BackgroundPositionsX = append(s.BackgroundPositionsX, l.Position)
		s.BackgroundPositionsY = append(s.BackgroundPositionsY, l.Position)
		s.BackgroundAttachments = append(s.BackgroundAttachments, l.Attachment)
		s.BackgroundOrigins = append(s.BackgroundOrigins, l.Origin)
		s.BackgroundClips = append(s.BackgroundClips, l.Clip)
	}
}

//nolint:gochecknoglobals // the tests' fixed values
var (
	repeatX = computed.BackgroundRepeat{X: computed.TileRepeat, Y: computed.TileNoRepeat}
	repeatY = computed.BackgroundRepeat{X: computed.TileNoRepeat, Y: computed.TileRepeat}
)

func TestABackgroundImageDrawsAtItsOwnSizeAtTheTopLeft(t *testing.T) {
	r := pictures(withImage(120, 24, nil))
	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 10, H: 6}, imgs[0].Rect, "never stretched over the box")
}

func TestABackgroundImageOfTwoPixelsAPointDrawsAtHalfItsPixels(t *testing.T) {
	r := pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Image.Density = 2
	}))
	imgs := r.of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 5, H: 3}, imgs[0].Rect, "an image-set()'s 2x picture")
}

func TestABackgroundImageIsPlacedFromTheRightAndCentred(t *testing.T) {
	r := pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Position = computed.BackgroundPosition{X: computed.Px(6), Y: computed.Percent(50), FromRight: true}
	}))
	assert.Equal(t, geom.Rect{X: 10 + 120 - 6 - 10, Y: 10 + (24-6)/2, W: 10, H: 6}, r.of("image")[0].Rect,
		"right 6px center, the select's arrow")
}

func TestABackgroundImageIsPlacedInThePaddingBox(t *testing.T) {
	b := withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Position = computed.BackgroundPosition{X: computed.Percent(100), Y: computed.Px(0), FromBottom: true}
	})
	b.Border = box.Edges{Top: 2, Right: 2, Bottom: 2, Left: 2}
	assert.Equal(t, geom.Rect{X: 10 + 2 + 116 - 10, Y: 10 + 2 + 20 - 6, W: 10, H: 6}, pictures(b).of("image")[0].Rect,
		"100% is the right edge, 0 from the bottom is the bottom edge, both inside the border")
}

func TestARepeatedBackgroundImageTilesThePaddingBoxClipped(t *testing.T) {
	b := withImage(25, 10, func(_ *computed.Computed,
		l *computed.BackgroundLayer) {
		l.Repeat = computed.BackgroundRepeat{}
	})
	r := pictures(b)
	imgs := r.of("image")
	require.Len(t, imgs, 6, "three across, two down")
	for _, o := range imgs {
		assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 25, H: 10}, o.Clip)
		assert.Equal(t, float32(10), o.Rect.W)
	}
	assert.Equal(t, geom.V2(30, 16), geom.V2(imgs[5].Rect.X, imgs[5].Rect.Y))
}

func TestARepeatedImageTilesBothWaysFromItsPosition(t *testing.T) {
	b := withImage(25, 10, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = computed.BackgroundRepeat{}
		l.Position = computed.BackgroundPosition{X: computed.Px(4), Y: computed.Px(0)}
	})
	xs := map[float32]bool{}
	for _, o := range pictures(b).of("image") {
		xs[o.Rect.X] = true
	}
	assert.True(t, xs[10+4-10], "a tile before the placed one fills the start")
	assert.True(t, xs[10+4], "the placed one")
}

func TestASelectDrawsNoBuiltInArrow(t *testing.T) {
	assert.Empty(t, paintOne(ctl(dom.Select, 120, 24)).of("triangles"), "its arrow is CSS's background image")
}

func TestAPlaceholderTakesItsPlaceholderColour(t *testing.T) {
	b := ctl(dom.Input, 100, 20, "type", "text", "placeholder", "Name")
	shadow := dom.NewText("Name")
	run := text(2, 0, "Name", b.Style)
	run.Node = shadow
	b.Append(run)
	dom.Data(b.Node).SetShadow(shadow)
	dom.Data(b.Node).SetPlaceholder(true)
	grey := color.Hex("#757575")
	b.Style.PlaceholderColor, b.Style.HasPlaceholder = grey, true
	assert.Equal(t, grey, paintOne(b).of("text")[0].Color)

	b.Style.HasPlaceholder = false
	assert.InDelta(t, 0.54, paintOne(b).of("text")[0].Color.A, 1e-6, "no ::placeholder rule: 54% of the colour")
}

func sized(w, h computed.Length) computed.BackgroundSize {
	return computed.BackgroundSize{Width: w, Height: h}
}

func TestABackgroundImageTakesItsBackgroundSize(t *testing.T) {
	auto := computed.Length{}
	r := pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Px(5), computed.Px(3))
	}))
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 5, H: 3}, r.of("image")[0].Rect, "a 2x picture drawn at its point size")
	r = pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Px(20), auto)
	}))
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 20, H: 12}, r.of("image")[0].Rect,
		"one length keeps the picture's proportions")
	r = pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(auto, computed.Px(3))
	}))
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 5, H: 3}, r.of("image")[0].Rect, "and so does a height alone")
}

func TestTileSize(t *testing.T) {
	auto, cover, contain := computed.Length{}, computed.BackgroundSize{Scale: computed.ScaleCover},
		computed.BackgroundSize{Scale: computed.ScaleContain}
	picture, gradient, area := geom.V2(10, 6), geom.Vec2{}, geom.V2(120, 24)
	for _, c := range []struct {
		why           string
		size          computed.BackgroundSize
		natural, area geom.Vec2
		want          geom.Vec2
	}{
		{"auto is the picture's own size", sized(auto, auto), picture, area, geom.V2(10, 6)},
		{"a percentage is of the padding box", sized(computed.Percent(50), computed.Percent(50)), picture, area, geom.V2(60,
			12)},
		{"a width alone keeps the proportions", sized(computed.Percent(50), auto), picture, area, geom.V2(60, 36)},
		{"so does a height alone", sized(auto, computed.Percent(50)), picture, area, geom.V2(20, 12)},
		{"a percentage and a length", sized(computed.Percent(25), computed.Px(10)), picture, area, geom.V2(30, 10)},
		{"calc() of both", sized(computed.Length{Kind: computed.Fixed, Px: -20, Percent: 100}, computed.Px(6)), picture, area,
			geom.V2(100, 6)},
		{"a negative calc() is nothing", sized(computed.Length{Kind: computed.Fixed, Px: -200, Percent: 100}, auto), picture,
			area, geom.V2(0, 0)},
		{"cover fills the wider side and overflows the other", cover, picture, area, geom.V2(120, 72)},
		{"contain fits the tighter side", contain, picture, area, geom.V2(40, 24)},
		{"cover in a tall box", cover, picture, geom.V2(24, 120), geom.V2(200, 120)},
		{"contain in a tall box rounds the side it scales, 14.4", contain, picture, geom.V2(24, 120), geom.V2(24, 14)},
		{"and up from a half, 7.5", contain, geom.V2(10, 3), geom.V2(25, 120), geom.V2(25, 8)},
		{"never under a point", contain, geom.V2(100, 1), geom.V2(20, 120), geom.V2(20, 1)},
		{"cover does not round, 16.5", cover, geom.V2(4, 6), geom.V2(11, 12), geom.V2(11, 16.5)},
		{"a gradient has no size: auto is the box", sized(auto, auto), gradient, area, area},
		{"cover too", cover, gradient, area, area},
		{"and contain", contain, gradient, area, area},
		{"its auto beside a width is the box's height", sized(computed.Percent(50), auto), gradient, area, geom.V2(60, 24)},
		{"and beside a height the box's width", sized(auto, computed.Px(10)), gradient, area, geom.V2(120, 10)},
		{"both given", sized(computed.Px(8), computed.Percent(25)), gradient, area, geom.V2(8, 6)},
	} {
		assert.Equal(t, c.want, tileSize(c.size, box.Sized(c.natural), c.area, 1), c.why)
	}
	assert.Equal(t, geom.V2(24, 14.5), tileSize(contain, box.Sized(picture), geom.V2(24, 120), 2),
		"on a 2x screen contain rounds to half a point, 14.4 to 29 pixels")
	assert.Equal(t, geom.V2(25, 7.5), tileSize(contain, box.Sized(geom.V2(10, 3)), geom.V2(25, 120), 0),
		"and not at all off the pixel grid")
}

func TestAPicturePlacedInItsBoxStartsOnADevicePixel(t *testing.T) {
	paint := func(w, h float32, edit func(s *computed.Computed, l *computed.BackgroundLayer)) []op {
		r := newRecorder()
		Paint(r, tree(el(0, 0, 400, 300, nil, withImage(w, h, edit))), Scale(2),
			Images(func(string) *twod.Texture { return arrow }))
		return r.of("image")
	}
	centred := paint(120, 70, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Px(8.25), computed.Px(41.25))
		l.Position = computed.BackgroundPosition{X: computed.Percent(50), Y: computed.Percent(50)}
	})
	assert.Equal(t, geom.Rect{X: 66, Y: 24.5, W: 8.5, H: 41.5}, centred[0].Rect,
		"from 65.875 and 24.375 to the pixels at 66 and 24.5, then 8.25 and 41.25 on, to those at 74.5 and 66")

	cover := paint(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Px(120), computed.Px(24.5))
		l.Position = computed.BackgroundPosition{X: computed.Px(0), Y: computed.Percent(50)}
	})
	assert.Equal(t, geom.Rect{X: 10, Y: 9.75, W: 120, H: 24.5}, cover[0].Rect,
		"one starting before the box keeps its place")

	across := paint(120, 70, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Px(36.25), computed.Px(24.75))
		l.Position = computed.BackgroundPosition{X: computed.Px(0.25), Y: computed.Percent(100)}
		l.Repeat = repeatX
	})
	assert.Equal(t, geom.Rect{X: 10.25 - 36.25, Y: 55.5, W: 36.25, H: 24.75}, across[0].Rect,
		"repeat-x: down it starts on a pixel, its size kept; across its tiles keep their place")
}

func TestACoverPictureIsPlacedByItsPositionAndCutToThePaddingBox(t *testing.T) {
	b := withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = computed.BackgroundSize{Scale: computed.ScaleCover}
		l.Position = computed.BackgroundPosition{X: computed.Percent(50), Y: computed.Percent(50)}
	})
	imgs := pictures(b).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10 + (24-72)/2, W: 120, H: 72}, imgs[0].Rect, "centred: cut above and below")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 24}, imgs[0].Clip)
}

func TestAContainPictureIsPlacedFromTheRightAndTiles(t *testing.T) {
	contain := func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = computed.BackgroundSize{Scale: computed.ScaleContain}
		l.Position = computed.BackgroundPosition{X: computed.Percent(100), Y: computed.Percent(0)}
	}
	imgs := pictures(withImage(120, 24, contain)).of("image")
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10 + 120 - 40, Y: 10, W: 40, H: 24}, imgs[0].Rect,
		"100% puts its right edge on the box's")

	imgs = pictures(withImage(120, 24, func(s *computed.Computed, l *computed.BackgroundLayer) {
		contain(s, l)
		l.Repeat = computed.BackgroundRepeat{}
	})).of("image")
	require.Len(t, imgs, 3, "three of the scaled picture fill the box")
	for i, o := range imgs {
		assert.Equal(t, geom.Rect{X: 10 + 40*float32(i), Y: 10, W: 40, H: 24}, o.Rect)
	}
}

func TestTilesAreTheSizeBackgroundSizeGives(t *testing.T) {
	half := func(repeat computed.BackgroundRepeat) []op {
		return pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
			l.Size = sized(computed.Percent(50), computed.Percent(50))
			l.Repeat = repeat
		})).of("image")
	}
	both := half(computed.BackgroundRepeat{})
	require.Len(t, both, 4, "two across, two down")
	assert.Equal(t, geom.Rect{X: 70, Y: 22, W: 60, H: 12}, both[3].Rect)
	across := half(repeatX)
	require.Len(t, across, 2, "repeat-x: one row")
	assert.Equal(t, geom.Rect{X: 70, Y: 10, W: 60, H: 12}, across[1].Rect)
	down := half(repeatY)
	require.Len(t, down, 2, "repeat-y: one column")
	assert.Equal(t, geom.Rect{X: 10, Y: 22, W: 60, H: 12}, down[1].Rect)

	placed := pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Percent(50), computed.Length{})
		l.Repeat = repeatX
		l.Position = computed.BackgroundPosition{X: computed.Px(30), Y: computed.Percent(100)}
	})).of("image")
	require.Len(t, placed, 3, "60 by 36 tiles from 30 in: one before, the placed one, one after")
	assert.Equal(t, geom.Rect{X: 10 + 30 - 60, Y: 10 + 24 - 36, W: 60, H: 36}, placed[0].Rect,
		"100% down puts the scaled picture's bottom on the box's")
}

func TestABackgroundOfNoSizeDrawsNothing(t *testing.T) {
	for _, size := range []computed.BackgroundSize{
		sized(computed.Px(0), computed.Length{}), sized(computed.Length{}, computed.Percent(0)), sized(computed.Px(0),
			computed.Px(4)),
	} {
		r := pictures(withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
			l.Size, l.Repeat = size, computed.BackgroundRepeat{}
		}))
		assert.Empty(t, r.of("image", "push"), "%+v", size)
	}
}

func TestAPictureFetchedLateIsSizedOnceItLands(t *testing.T) {
	b := withImage(120, 24, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = computed.BackgroundSize{Scale: computed.ScaleContain}
	})
	var landed *twod.Texture
	paint := func() []op {
		r := newRecorder()
		Paint(r, tree(el(0, 0, 400, 300, nil, b)), Images(func(string) *twod.Texture { return landed }))
		return r.of("image")
	}
	assert.Empty(t, paint(), "nothing while it is on its way")
	landed = arrow
	imgs := paint()
	require.Len(t, imgs, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 40, H: 24}, imgs[0].Rect)
}

func TestAPictureReachingARoundedCornerIsCutByIt(t *testing.T) {
	cover := pictures(withImage(120, 24, func(s *computed.Computed, l *computed.BackgroundLayer) {
		rounded(8)(s)
		l.Size = computed.BackgroundSize{Scale: computed.ScaleCover}
	}))
	clip := cover.of("push-round")
	require.Len(t, clip, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 24}, clip[0].Rect)
	assert.Equal(t, [4]float32{8, 8, 8, 8}, clip[0].Radii)

	tiled := pictures(withImage(120, 24, func(s *computed.Computed, l *computed.BackgroundLayer) {
		rounded(8)(s)
		l.Repeat = computed.BackgroundRepeat{}
	}))
	assert.Len(t, tiled.of("push-round"), 1, "tiles reach the corners")

	arrowed := pictures(withImage(120, 24, func(s *computed.Computed, l *computed.BackgroundLayer) {
		rounded(8)(s)
		l.Position = computed.BackgroundPosition{X: computed.Px(6), Y: computed.Percent(50), FromRight: true}
	}))
	assert.Empty(t, arrowed.of("push-round"), "a picture clear of the corners needs no curve")
	assert.Len(t, arrowed.of("image"), 1)
}

// withGradient is a box of 120×24 with a gradient behind it.
func withGradient(edit func(s *computed.Computed, l *computed.BackgroundLayer)) *box.Box {
	return el(10, 10, 120, 24, func(s *computed.Computed) {
		l := computed.BackgroundLayer{Image: computed.Image{Gradient: &computed.Gradient{Angle: 90, Stops: stops(red, blue)}},
			Position: computed.TopLeft}
		if edit != nil {
			edit(s, &l)
		}
		stacked(s, l)
	})
}

func TestAGradientTakesItsBackgroundSizePositionAndRepeat(t *testing.T) {
	whole := pictures(withGradient(nil)).of("gradient")
	require.Len(t, whole, 1)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 24}, whole[0].Rect, "auto is the padding box")

	for _, scale := range []computed.BackgroundScale{computed.ScaleCover, computed.ScaleContain} {
		m := pictures(withGradient(func(_ *computed.Computed,
			l *computed.BackgroundLayer) {
			l.Size.Scale = scale
		})).of("gradient")
		require.Len(t, m, 1)
		assert.Equal(t, whole[0].Rect, m[0].Rect, "cover and contain too")
	}

	one := pictures(withGradient(func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Percent(25), computed.Percent(50))
		l.Repeat = computed.NoRepeat
		l.Position = computed.BackgroundPosition{X: computed.Percent(100), Y: computed.Percent(100)}
	})).of("gradient")
	require.Len(t, one, 1)
	assert.Equal(t, geom.Rect{X: 10 + 90, Y: 10 + 12, W: 30, H: 12}, one[0].Rect, "its box is sized, then placed")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 24}, one[0].Clip)

	tiled := pictures(withGradient(func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Size = sized(computed.Percent(25), computed.Length{})
	})).of("gradient")
	require.Len(t, tiled, 4, "a quarter wide and the box high: four across")
	assert.Equal(t, geom.Rect{X: 100, Y: 10, W: 30, H: 24}, tiled[3].Rect)

	round := pictures(withGradient(func(s *computed.Computed, l *computed.BackgroundLayer) {
		rounded(8)(s)
		l.Size = sized(computed.Percent(25), computed.Length{})
	}))
	require.Len(t, round.of("push-round"), 1, "one curve round all the tiles")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 24}, round.of("push-round")[0].Rect)
}

func TestRepeatXAndRepeatYTileAlongOneAxisOnly(t *testing.T) {
	across := pictures(withImage(25, 10, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = repeatX
	})).of("image")
	require.Len(t, across, 3, "repeat-x: one row")
	down := pictures(withImage(25, 10, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Repeat = repeatY
	})).of("image")
	require.Len(t, down, 2, "repeat-y: one column")
	assert.Equal(t, down[0].Rect.X, down[1].Rect.X)
}

func TestABackgroundFillsItsClipBoxAndStartsAtItsOrigin(t *testing.T) {
	framed := func(edit func(s *computed.Computed, l *computed.BackgroundLayer)) *box.Box {
		b := withImage(120, 40, func(s *computed.Computed, l *computed.BackgroundLayer) {
			s.Background = red
			edit(s, l)
		})
		b.Border = box.Edges{Top: 2, Right: 2, Bottom: 2, Left: 2}
		b.Padding = box.Edges{Top: 3, Right: 3, Bottom: 3, Left: 3}
		return b
	}
	r := pictures(framed(func(*computed.Computed, *computed.BackgroundLayer) {}))
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 40}, r.of("rect")[0].Rect, "the colour under the border")
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: 10, H: 6}, r.of("image")[0].Rect, "the picture from the padding box")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 40}, r.of("image")[0].Clip, "and under the border where it tiles")

	r = pictures(framed(func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Clip, l.Origin = computed.UnderPadding, computed.UnderBorder
	}))
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: 116, H: 36}, r.of("rect")[0].Rect)
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 10, H: 6}, r.of("image")[0].Rect)
	assert.Equal(t, geom.Rect{X: 12, Y: 12, W: 116, H: 36}, r.of("image")[0].Clip)

	r = pictures(framed(func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Clip, l.Origin = computed.UnderContent, computed.UnderContent
	}))
	assert.Equal(t, geom.Rect{X: 15, Y: 15, W: 110, H: 30}, r.of("rect")[0].Rect)
	assert.Equal(t, geom.Rect{X: 15, Y: 15, W: 10, H: 6}, r.of("image")[0].Rect)
}

func TestAFixedBackgroundIsPlacedInTheViewportAndALocalOneScrolls(t *testing.T) {
	fixed := withImage(120, 40, func(_ *computed.Computed, l *computed.BackgroundLayer) {
		l.Attachment = computed.AttachFixed
		l.Position = computed.BackgroundPosition{X: computed.Px(20), Y: computed.Px(15)}
	})
	img := pictures(fixed).of("image")[0]
	assert.Equal(t, geom.Rect{X: 20, Y: 15, W: 10, H: 6}, img.Rect, "from the viewport's corner, wherever the box is")
	assert.Equal(t, geom.Rect{X: 10, Y: 10, W: 120, H: 40}, img.Clip, "shown where the box is")

	scroller := func(a computed.BackgroundAttachment) *box.Box {
		b := withImage(120, 40, func(s *computed.Computed, l *computed.BackgroundLayer) {
			l.Attachment = a
			s.Overflow = computed.Size[computed.Overflow]{Width: computed.Scroll, Height: computed.Scroll}
		})
		b.Content, b.Scroll = geom.V2(120, 400), geom.V2(0, 4)
		return b
	}
	assert.Equal(t, geom.V2(10, 10), placeOfImage(scroller(computed.AttachScroll)),
		"a background stays in its box as the content scrolls")
	assert.Equal(t, geom.V2(10, 6), placeOfImage(scroller(computed.AttachLocal)), "a local one goes with the content")
}

func placeOfImage(b *box.Box) geom.Vec2 {
	r := pictures(b).of("image")[0].Rect
	return geom.V2(r.X, r.Y)
}

func TestAnInlineOverSeveralLinesShowsItsBackgroundAsOneBoxSliced(t *testing.T) {
	seen := func(b *box.Box) []geom.Rect {
		var out []geom.Rect
		for _, o := range pictures(b).of("image") {
			if in := intersect(o.Rect, o.Clip); in.W > 0 && in.H > 0 {
				out = append(out, o.Rect)
			}
		}
		return out
	}
	b := withImage(100, 20, func(s *computed.Computed, l *computed.BackgroundLayer) {
		s.Display = computed.Inline
		l.Position = computed.BackgroundPosition{X: computed.Percent(100), Y: computed.Percent(50)}
	})
	b.Padding = box.Edges{Right: 12}
	b.Fragments = []geom.Rect{{X: 30, Y: 0, W: 70, H: 10}, {X: 0, Y: 10, W: 52, H: 10}}
	assert.Equal(t, []geom.Rect{{X: 10 + 52 - 10, Y: 10 + 10 + 2, W: 10, H: 6}}, seen(b),
		"a picture at the right shows at the end of the last line, not of each")

	b = withImage(100, 20, func(s *computed.Computed, _ *computed.BackgroundLayer) { s.Display = computed.Inline })
	b.Fragments = []geom.Rect{{X: 30, Y: 0, W: 70, H: 10}, {X: 0, Y: 10, W: 52, H: 10}}
	assert.Equal(t, []geom.Rect{{X: 10 + 30, Y: 10, W: 10, H: 6}}, seen(b), "one at the left at the start of the first")
}
