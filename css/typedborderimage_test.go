package css_test

import (
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// borderImageDeclarations are how a border's picture is cut, by the text of each.
func borderImageDeclarations() map[string]style.Declaration {
	ten, twenty := style.SlicePixels(10), style.SlicePixels(20)
	thirty, forty := style.SlicePixels(30), style.SlicePixels(40)
	third, six := style.SlicePercent(33.5), style.SlicePixels(6)
	sixteen := style.SlicePixels(16)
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
	}
}

func TestABorderImageWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, borderImageDeclarations())
}

// refusedBorderImages are cuts the types let a border's picture be given that CSS has
// no text for, by what that text would be.
func refusedBorderImages() map[string]style.Declaration {
	ten, below := style.SlicePixels(10), style.SlicePixels(-1)

	return map[string]style.Declaration{
		"border-image-slice: -1":          style.BorderImageSlice(below),
		"border-image-slice: -5%":         style.BorderImageSlice(style.SlicePercent(-5)),
		"border-image-slice: 10 10 -1 10": style.BorderImageSlice(style.SliceSides(ten, ten, below, ten)),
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
