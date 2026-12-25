package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAMaskIsReadAsABackgroundIsLayerByLayer(t *testing.T) {
	s := gridOf(t, "mask-image: url(https://x/i.svg), linear-gradient(#000, transparent); mask-size: 12px 50%; "+
		"mask-repeat: no-repeat, space round; mask-position: right 2px top 50%, center; mask-mode: luminance; "+
		"mask-origin: padding-box, content-box; mask-clip: no-clip; mask-composite: subtract, exclude")
	require.Equal(t, 2, s.MaskLayers())
	top, bottom := s.MaskLayer(0), s.MaskLayer(1)
	assert.Equal(t, "https://x/i.svg", top.Image.Source)
	assert.NotNil(t, bottom.Image.Gradient, "a gradient is a mask")
	assert.Equal(t, computed.Px(12), bottom.Size.Width, "a shorter list starts again")
	assert.InDelta(t, 50, bottom.Size.Height.Percent, 1e-6)
	assert.Equal(t, computed.NoRepeat, top.Repeat)
	assert.Equal(t, computed.BackgroundRepeat{X: computed.TileSpace, Y: computed.TileRound}, bottom.Repeat)
	if p := top.Position; p.X != computed.Px(2) || !p.FromRight || p.Y.Percent != 50 || p.FromBottom {
		t.Errorf("mask-position %v, want 2px from the right, 50%%", p)
	}
	assert.Equal(t, computed.MaskLuminance, bottom.Mode)
	assert.Equal(t, computed.UnderPadding, top.Origin)
	assert.Equal(t, computed.UnderContent, bottom.Origin)
	assert.Equal(t, computed.NoClip, bottom.Clip)
	assert.Equal(t, computed.CompositeSubtract, top.Composite)
	assert.Equal(t, computed.CompositeExclude, bottom.Composite)
	assert.True(t, s.Masked())
	assert.Equal(t, computed.Image{}, s.BackgroundLayer(0).Image, "a mask is no background")
}

func TestAMaskOfNoPictureMasksNothing(t *testing.T) {
	s := gridOf(t, "mask-image: url(a.png); mask-repeat: repeat-y; mask-image: none")
	assert.False(t, s.Masked())
	assert.Equal(t, computed.BackgroundRepeat{X: computed.TileNoRepeat}, s.MaskLayer(0).Repeat)
	assert.False(t, gridOf(t, "mask-image: none, none").Masked())
	assert.True(t, gridOf(t, "mask-image: none, url(a.png)").Masked())

	unset := gridOf(t, "")
	l := unset.MaskLayer(0)
	assert.Equal(t, computed.TopLeft, l.Position)
	assert.Equal(t, computed.InitialBox, l.Origin, "the border box, for a mask")
	assert.Equal(t, computed.MaskMatchSource, l.Mode)
	assert.Equal(t, computed.CompositeAdd, l.Composite)
}

func TestTheMaskShorthandSetsEachLayersLonghands(t *testing.T) {
	s := gridOf(t, "mask-mode: luminance; mask: linear-gradient(red, blue) center / 10px no-repeat padding-box "+
		"content-box subtract alpha, url(x.png) view-box")
	require.Equal(t, 2, s.MaskLayers())
	top, bottom := s.MaskLayer(0), s.MaskLayer(1)
	assert.NotNil(t, top.Image.Gradient)
	assert.InDelta(t, 50, top.Position.X.Percent, 1e-6)
	assert.InDelta(t, 50, top.Position.Y.Percent, 1e-6)
	assert.Equal(t, computed.Px(10), top.Size.Width)
	assert.Equal(t, computed.NoRepeat, top.Repeat)
	assert.Equal(t, computed.UnderPadding, top.Origin)
	assert.Equal(t, computed.UnderContent, top.Clip)
	assert.Equal(t, computed.CompositeSubtract, top.Composite)
	assert.Equal(t, computed.MaskAlpha, top.Mode)
	assert.Equal(t, "x.png", bottom.Image.Source)
	assert.Equal(t, computed.ViewBox, bottom.Origin, "one box is the origin and the clip")
	assert.Equal(t, computed.ViewBox, bottom.Clip)
	assert.Equal(t, computed.MaskMatchSource, bottom.Mode, "what a layer leaves out is reset")
	assert.Equal(t, computed.CompositeAdd, bottom.Composite)

	s = gridOf(t, "mask: url(x.png) border-box no-clip")
	assert.Equal(t, computed.NoClip, s.MaskLayer(0).Clip)
	assert.False(t, gridOf(t, "mask-image: url(a.png); mask: none").Masked())
}

func TestWhatAMaskDoesNotDrawIsRefused(t *testing.T) {
	for _, decl := range []string{
		"mask-position: right 2px center",
		"mask-composite: source-over",
		"mask-mode: luminosity",
		"mask-clip: margin-box",
		"mask-origin: no-clip",
		"mask: url(a.png) no-clip border-box",
		"mask: url(a.png) url(b.png)",
		"mask: url(a.png) / 10px",
		"mask-image: url(a.png), ",
	} {
		_, warns := Parse("t.css", "div { "+decl+" }")
		assert.Len(t, warns, 1, decl)
	}
}

func TestChromesOwnMaskNamesAreReadAsTheirPlainOnes(t *testing.T) {
	s := computedOf(t, `-webkit-mask: url(a.png) center / 10px no-repeat padding-box; -webkit-mask-position: 3px 4px;
		-webkit-mask-composite: xor; -webkit-mask-size: contain`)
	l := s.MaskLayer(0)
	assert.Equal(t, "a.png", l.Image.Source)
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(3), Y: computed.Px(4)}, l.Position)
	assert.Equal(t, computed.ScaleContain, l.Size.Scale)
	assert.Equal(t, computed.UnderPadding, l.Clip)
	assert.Equal(t, computed.CompositeXor, l.Composite, "xor is kept as written")
	assert.Equal(t, computed.CompositeExclude, l.Composite.Plain(), "and joins as exclude")
	for word, as := range map[string]computed.MaskComposite{
		"source-over": computed.CompositeSourceOver, "destination-in": computed.CompositeDestinationIn,
		"COPY": computed.CompositeCopy, "plus-lighter": computed.CompositePlusLighter,
	} {
		assert.Equal(t, as, computedOf(t, "-webkit-mask-composite: "+word).MaskLayer(0).Composite, word)
	}
	_, warns := Parse("t.css", "div { mask-composite: copy; -webkit-mask-composite: plus-darker; "+
		"-webkit-mask: url(a.png) no-clip }", Browser())
	assert.Len(t, warns, 3, "the plain property refuses the compositing words, as Chrome refuses plus-darker and no-clip")
	l = computedOf(t, "-webkit-mask: url(a.png) right 4px top / 10px; "+
		"-webkit-mask-position: center bottom 3px, left 2px center").MaskLayer(0)
	half := computed.Length{Kind: computed.Fixed, Percent: 50, IsPercent: true}
	assert.Equal(t, computed.BackgroundPosition{X: half, Y: computed.Px(3), FromBottom: true}, l.Position)

	s = computedOf(t, `-webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0);
		-webkit-mask-composite: xor; mask-composite: exclude`)
	require.Equal(t, 2, s.MaskLayers(), "the gradient border")
	assert.Equal(t, computed.UnderContent, s.MaskLayer(0).Clip)
	assert.Equal(t, computed.CompositeExclude, s.MaskLayer(0).Composite)
	l = computedOf(t, "-webkit-mask: url(a.png) right 4px top / 10px").MaskLayer(0)
	top := computed.Length{Kind: computed.Fixed, IsPercent: true}
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(4), Y: top, FromRight: true}, l.Position,
		"three values, as Chrome's own longhands take them")
}

func TestChromesMaskPositionAxesAreTheLonghandsOfMaskPosition(t *testing.T) {
	percent := func(v float32) computed.Length {
		return computed.Length{Kind: computed.Fixed, Percent: v, IsPercent: true}
	}
	s := computedOf(t, `-webkit-mask-image: url(a.png), url(a.png), url(a.png);
		-webkit-mask-position: right 4px bottom; -webkit-mask-position-x: center, left 2px`)
	bottom := computed.BackgroundPosition{Y: percent(0), FromBottom: true}
	assert.Equal(t, computed.BackgroundPosition{X: percent(50), Y: bottom.Y, FromBottom: true}, s.MaskLayer(0).Position)
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(2), Y: bottom.Y, FromBottom: true}, s.MaskLayer(1).Position)
	assert.Equal(t, computed.BackgroundPosition{X: percent(50), Y: bottom.Y, FromBottom: true}, s.MaskLayer(2).Position,
		"the x list repeats")
	l := computedOf(t, "-webkit-mask-position-y: bottom 3px; mask-position: 5px").MaskLayer(0)
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(5), Y: percent(50)}, l.Position,
		"the shorthand later sets both")
	l = computedOf(t, "-webkit-mask: url(a.png) left 2px top 3px; -webkit-mask-position-y: bottom 1px").MaskLayer(0)
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(2), Y: computed.Px(1), FromBottom: true}, l.Position)
	for _, decl := range []string{"-webkit-mask-position-x: top", "-webkit-mask-position-y: left 2px",
		"-webkit-mask-position-x: 1px 2px", "-webkit-mask-position-y: center 2px"} {
		_, warns := Parse("t.css", "div { "+decl+" }", Browser())
		assert.Len(t, warns, 1, decl)
	}
}

func TestChromesMaskBoxImageIsABorderImageThatMasks(t *testing.T) {
	mb := computedOf(t, "-webkit-mask-box-image: url(m.png) 8 4 / 12px 2 / 3px round stretch").MaskBoxImage
	assert.Equal(t, "m.png", mb.Image.Source)
	eight := computed.ImageSlice{V: 8}
	four := computed.ImageSlice{V: 4}
	assert.Equal(t, computed.Sides[computed.ImageSlice]{Top: eight, Right: four, Bottom: eight, Left: four},
		mb.Image.Slice)
	assert.True(t, mb.Image.Fill, "the shorthand fills the middle, as Chrome's does")
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthLength, V: 12}, mb.Width.Top)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthTimes, V: 2}, mb.Width.Left)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthLength, V: 3}, mb.Outset.Bottom)
	assert.Equal(t, [2]computed.ImageRepeat{computed.RepeatRound, computed.RepeatStretch}, mb.Repeat)
	assert.True(t, computedOf(t, "-webkit-mask-box-image-source: url(m.png)").Masked())

	mb = computedOf(t, "-webkit-mask-box-image-source: url(m.png); -webkit-mask-box-image-slice: 8").MaskBoxImage
	assert.False(t, mb.Image.Fill, "the longhand fills only with fill")
	mb = computedOf(t, "").MaskBoxImage
	assert.True(t, mb.Image.Fill, "0 fill at first")
	assert.Equal(t, computed.WidthAuto, mb.Width.Right.Kind)
	_, warns := Parse("t.css", "div { -webkit-mask-box-image: url(a.png) 8 / / ; }", Browser())
	assert.Len(t, warns, 1)
}

// computedOf is the style of a div under decls, read as a browser's sheet.
func computedOf(t *testing.T, decls string) *computed.Computed {
	t.Helper()
	sh, warns := Parse("b.css", "#d { "+decls+" }", Browser())
	require.Empty(t, warns)
	d := el(dom.Div, "d")
	cascade.Compute(page(d), []*Sheet{sh})
	return styleOf(d)
}

func TestABorderImageSourceIsAPictureOrAGradient(t *testing.T) {
	_, warns := ParseInline("border-image-source: linear-gradient(45deg, blue, orange)", Browser())
	assert.Empty(t, warns, "a gradient is an image")

	gradient := computedOf(t, "border-image-source: linear-gradient(45deg, blue, orange)")
	assert.Empty(t, gradient.BorderImage.Source, "no picture named after the gradient's first argument")
	assert.NotNil(t, gradient.BorderImage.Gradient)

	picture := computedOf(t, "border-image-source: url(frame.png)")
	assert.Equal(t, "frame.png", picture.BorderImage.Source)
	assert.Nil(t, picture.BorderImage.Gradient)
}
