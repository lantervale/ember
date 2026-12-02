package css

import "github.com/lantervale/ember/ui/internal/style"

// minMaxSizeText writes a min or max size as getComputedStyle reads it,
// moving or still, so the two read alike: a calc-size() of a keyword as
// Chrome writes it, its length before the size's multiple; "" where a
// percentage or a kept calculation is in it.
func minMaxSizeText(get func(*style.Computed) *style.Length) func(*style.Computed) string {
	return func(s *style.Computed) string {
		l := *get(s)
		if !l.Sized || l.Kind == style.Fixed {
			return lengthValue(l)
		}
		if l.IsPercent || keepsCalc(l) {
			return ""
		}
		basis := lengthValue(style.Length{Kind: l.Kind})
		calculation := decimal(l.Px) + "px + size * " + decimal(l.Scale)

		return "calc-size(" + basis + ", " + calculation + ")"
	}
}

func minWidthOf(c *style.Computed) *style.Length  { return &c.MinSize.Width }
func minHeightOf(c *style.Computed) *style.Length { return &c.MinSize.Height }
func maxWidthOf(c *style.Computed) *style.Length  { return &c.MaxSize.Width }
func maxHeightOf(c *style.Computed) *style.Length { return &c.MaxSize.Height }

var (
	_ = writes("min-width", minMaxSizeText(minWidthOf), always)
	_ = writes("min-height", minMaxSizeText(minHeightOf), always)
	_ = writes("max-width", minMaxSizeText(maxWidthOf), always)
	_ = writes("max-height", minMaxSizeText(maxHeightOf), always)
)
