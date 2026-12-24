package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestTheWidthsOutsetsAndRepeatsOfAnImageAreResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	type drawn struct {
		width, outset computed.Sides[computed.ImageWidth]
		repeat        [2]computed.ImageRepeat
	}
	times := func(v float32) computed.ImageWidth { return computed.ImageWidth{Kind: computed.WidthTimes, V: v} }
	px := func(v float32) computed.ImageWidth { return computed.ImageWidth{Kind: computed.WidthLength, V: v} }
	percent := func(v float32) computed.ImageWidth { return computed.ImageWidth{Kind: computed.WidthPercent, V: v} }

	widths := map[string]computed.Sides[computed.ImageWidth]{
		"1 2em auto 10%": {
			Top:    times(1),
			Right:  px(20),
			Bottom: computed.ImageWidth{Kind: computed.WidthAuto},
			Left:   percent(10),
		},
	}
	outsets := map[string]computed.Sides[computed.ImageWidth]{
		"3":           computed.All(times(3)),
		"1px 2em 3px": {Top: px(1), Right: px(20), Bottom: px(3), Left: px(20)},
	}
	repeats := map[string][2]computed.ImageRepeat{
		"round space": {computed.RepeatRound, computed.RepeatSpace},
		"repeat":      {computed.RepeatTile, computed.RepeatTile},
	}

	for _, image := range []struct {
		width, outset, repeat string
		drawn                 func(*computed.Rare) drawn
	}{
		{
			width:  propBorderImageWidth,
			outset: propBorderImageOutset,
			repeat: propBorderImageRepeat,
			drawn: func(r *computed.Rare) drawn {
				return drawn{width: r.BorderImageWidth, outset: r.BorderImageOutset, repeat: r.BorderImageRepeat}
			},
		},
		{
			width:  propMaskBorderWidth,
			outset: propMaskBorderOutset,
			repeat: propMaskBorderRepeat,
			drawn: func(r *computed.Rare) drawn {
				return drawn{width: r.MaskBorder.Width, outset: r.MaskBorder.Outset, repeat: r.MaskBorder.Repeat}
			},
		},
		{
			width:  propMaskBoxWidth,
			outset: propMaskBoxOutset,
			repeat: propMaskBoxRepeat,
			drawn: func(r *computed.Rare) drawn {
				return drawn{width: r.MaskBoxImage.Width, outset: r.MaskBoxImage.Outset, repeat: r.MaskBoxImage.Repeat}
			},
		},
	} {
		onBoth := func(property, value string) [2]drawn {
			style := resolvedOn(t, Element{}, "font-size: 10px; "+property+": "+value)
			child := inheriting(t, style, property)

			return [2]drawn{image.drawn(style.OwnRare()), image.drawn(child.OwnRare())}
		}

		for value, want := range widths {
			for _, got := range onBoth(image.width, value) {
				assert.Equal(t, want, got.width, "%s: %s", image.width, value)
			}
		}
		for value, want := range outsets {
			for _, got := range onBoth(image.outset, value) {
				assert.Equal(t, want, got.outset, "%s: %s", image.outset, value)
			}
		}
		for value, want := range repeats {
			for _, got := range onBoth(image.repeat, value) {
				assert.Equal(t, want, got.repeat, "%s: %s", image.repeat, value)
			}
		}
	}
}

func TestAMaskBordersModeIsStoredAndInherited(t *testing.T) {
	t.Parallel()

	for value, luminance := range map[string]bool{"luminance": true, "alpha": false} {
		style := resolvedOn(t, Element{}, "mask-border-mode: "+value)

		assert.Equal(t, luminance, style.OwnRare().MaskBorderLuminance, value)
		assert.Equal(t, luminance, inheriting(t, style, "mask-border-mode").OwnRare().MaskBorderLuminance, value)
	}
}

func TestTheBorderImageLonghandsAreReadOnceAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		propBorderImageSource, propBorderImageSlice, propBorderImageWidth, propBorderImageOutset, propBorderImageRepeat,
		propMaskBoxSource, propMaskBoxSlice, propMaskBoxWidth, propMaskBoxOutset, propMaskBoxRepeat,
		propMaskBorderSource, propMaskBorderSlice, propMaskBorderWidth, propMaskBorderOutset, propMaskBorderRepeat,
		propMaskBorderMode,
	} {
		assert.NotNil(t, languageProps[name].read, name)
	}
}
