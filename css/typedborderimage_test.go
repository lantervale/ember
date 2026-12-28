package css_test

import (
	"math"
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// borderImageDeclarations are how a border's picture is cut and laid out, by the
// text of each.
func borderImageDeclarations() map[string]style.Declaration {
	ten, twenty := style.SlicePixels(10), style.SlicePixels(20)
	thirty, forty := style.SlicePixels(30), style.SlicePixels(40)
	twice := style.BorderImageWidthTimes(2)
	four, eight := style.BorderImageWidthOf(style.Px(4)), style.BorderImageWidthOf(style.Px(8))
	tenth, auto := style.BorderImageWidthOf(style.Percent(10)), style.BorderImageWidthOf(style.Auto)
	third, six := style.SlicePercent(33.5), style.SlicePixels(6)
	sixteen := style.SlicePixels(16)
	across := [2]style.BorderImageRepeatKind{style.BorderImageRound, style.BorderImageStretch}
	every := style.SliceFill(style.SliceSides(ten, twenty, thirty, forty))

	return map[string]style.Declaration{
		"border-image-slice: 16":               style.BorderImageSlice(sixteen),
		"border-image-slice: 16 fill":          style.BorderImageSlice(style.SliceFill(sixteen)),
		"border-image-slice: 0":                style.BorderImageSlice(style.SlicePixels(0)),
		"border-image-slice: 25%":              style.BorderImageSlice(style.SlicePercent(25)),
		"border-image-slice: 33.5% 6":          style.BorderImageSlice(style.SliceSides(third, six, third, six)),
		"border-image-slice: 10 20":            style.BorderImageSlice(style.SliceSides(ten, twenty, ten, twenty)),
		"border-image-slice: 10 20 30":         style.BorderImageSlice(style.SliceSides(ten, twenty, thirty, twenty)),
		"border-image-slice: 10 20 30 40 fill": style.BorderImageSlice(every),
		"border-image-slice: inherit":          style.BorderImageSlice(style.Inherit),

		"border-image-width: 1":              style.BorderImageWidth(style.BorderImageWidthTimes(1)),
		"border-image-width: 2.5":            style.BorderImageWidth(style.BorderImageWidthTimes(2.5)),
		"border-image-width: 0":              style.BorderImageWidth(style.BorderImageWidthTimes(0)),
		"border-image-width: 16px":           style.BorderImageWidth(style.BorderImageWidthOf(style.Px(16))),
		"border-image-width: 1.5em":          style.BorderImageWidth(style.BorderImageWidthOf(style.Em(1.5))),
		"border-image-width: 10%":            style.BorderImageWidth(tenth),
		"border-image-width: auto":           style.BorderImageWidth(auto),
		"border-image-width: 4px 8px":        style.BorderImageWidth([4]style.BorderImageWidthSide{four, eight, four, eight}),
		"border-image-width: 2 4px 10% auto": style.BorderImageWidth([4]style.BorderImageWidthSide{twice, four, tenth, auto}),
		"border-image-width: initial":        style.BorderImageWidth(style.Initial),

		"border-image-repeat: stretch":       style.BorderImageRepeat(style.BorderImageStretch),
		"border-image-repeat: repeat":        style.BorderImageRepeat(style.BorderImageTile),
		"border-image-repeat: round":         style.BorderImageRepeat(style.BorderImageRound),
		"border-image-repeat: space":         style.BorderImageRepeat(style.BorderImageSpace),
		"border-image-repeat: round stretch": style.BorderImageRepeat(across),
		"border-image-repeat: unset":         style.BorderImageRepeat(style.Unset),
	}
}

func TestABorderImageWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, borderImageDeclarations())
}

// refusedBorderImages are cuts and widths the types let a border's picture be given
// that CSS has no text for, by what that text would be.
func refusedBorderImages() map[string]style.Declaration {
	ten, below := style.SlicePixels(10), style.SlicePixels(-1)
	once, under := style.BorderImageWidthTimes(1), style.BorderImageWidthTimes(-1)

	return map[string]style.Declaration{
		"border-image-slice: -1":          style.BorderImageSlice(below),
		"border-image-slice: -5%":         style.BorderImageSlice(style.SlicePercent(-5)),
		"border-image-slice: 10 10 -1 10": style.BorderImageSlice(style.SliceSides(ten, ten, below, ten)),
		"border-image-width: -1":          style.BorderImageWidth(under),
		"border-image-width: -2px":        style.BorderImageWidth(style.BorderImageWidthOf(style.Px(-2))),
		"border-image-width: -10%":        style.BorderImageWidth(style.BorderImageWidthOf(style.Percent(-10))),
		"border-image-width: min-content": style.BorderImageWidth(style.BorderImageWidthOf(style.MinContent)),
		"border-image-width: none":        style.BorderImageWidth(style.BorderImageWidthOf(style.NoLimit)),
		"border-image-width: NaN":         style.BorderImageWidth(style.BorderImageWidthTimes(math.NaN())),
		"border-image-width: NaN%":        style.BorderImageWidth(style.BorderImageWidthOf(style.Percent(math.NaN()))),
		"border-image-width: +Infpx":      style.BorderImageWidth(style.BorderImageWidthOf(style.Px(math.Inf(1)))),
		"border-image-width: 1 -1":        style.BorderImageWidth([4]style.BorderImageWidthSide{once, under, once, under}),
	}
}

func TestASheetDropsFromGoTheBorderImagesATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedBorderImages() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
