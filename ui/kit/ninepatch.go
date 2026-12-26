package kit

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// NinePatch is a div of class "kit-nine-patch" drawing
// the image src stretched, its corners and edges kept at the margins
// left, top, right and bottom (in image pixels, one per point), its
// children inside them. It is CSS's border-image, the margins its border
// widths. src is an image of the Document's stylesheets' files.
//
// The patch is the element's own style, over the rules of a sheet: a class styles the
// rest of it.
func NinePatch(src string, left, top, right, bottom float32, args ...ui.Arg) *ui.Node {
	cuts := style.SliceSides(
		style.SlicePixels(float64(top)),
		style.SlicePixels(float64(right)),
		style.SlicePixels(float64(bottom)),
		style.SlicePixels(float64(left)),
	)

	patch := html.Div(
		ui.Class("kit-nine-patch"),
		ui.Styled(
			style.BorderStyle(style.BorderSolid),
			style.BorderColor(style.Transparent),
			style.BorderTopWidth(points(top)),
			style.BorderRightWidth(points(right)),
			style.BorderBottomWidth(points(bottom)),
			style.BorderLeftWidth(points(left)),
			style.BorderImageSource(style.Picture(src)),
			style.BorderImageSlice(style.SliceFill(cuts)),
		),
	)
	for _, arg := range args {
		arg.Apply(patch)
	}

	return patch
}
