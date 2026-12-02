package css

import "github.com/lantervale/ember/ui/internal/style"

// A border's widths are px held as numbers, and its corners' radii pairs
// of lengths: they are written from their style while they move.
var (
	_ = writes("border-top-width", borderWidthText(0), whileMoving)
	_ = writes("border-right-width", borderWidthText(1), whileMoving)
	_ = writes("border-bottom-width", borderWidthText(2), whileMoving)
	_ = writes("border-left-width", borderWidthText(3), whileMoving)

	_ = writes("border-top-left-radius", radiusText(topLeftOf), whileMoving)
	_ = writes("border-top-right-radius", radiusText(topRightOf), whileMoving)
	_ = writes("border-bottom-right-radius", radiusText(bottomRightOf), whileMoving)
	_ = writes("border-bottom-left-radius", radiusText(bottomLeftOf), whileMoving)
)

// borderWidthText writes the computed width of the side i, top first,
// which a border-style of none leaves as it is.
func borderWidthText(i int) func(s *style.Computed) string {
	return func(s *style.Computed) string {
		width := *sideOf(&s.BorderWidth, i)
		return lengthValue(style.Px(width))
	}
}

// radiusText writes the radius of the corner corner reads: one length
// when the corner is round, its width then its height when it is not.
func radiusText(corner func(s *style.Computed) style.Size[style.Length]) func(s *style.Computed) string {
	return func(s *style.Computed) string {
		r := corner(s)
		width := lengthValue(r.Width)
		height := lengthValue(r.Height)
		if width == height {
			return width
		}
		return width + " " + height
	}
}

func topLeftOf(s *style.Computed) style.Size[style.Length] { return s.Radius.TopLeft }

func topRightOf(s *style.Computed) style.Size[style.Length] { return s.Radius.TopRight }

func bottomRightOf(s *style.Computed) style.Size[style.Length] { return s.Radius.BottomRight }

func bottomLeftOf(s *style.Computed) style.Size[style.Length] { return s.Radius.BottomLeft }
