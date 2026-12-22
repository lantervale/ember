package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

var _ = writes(propFontStretch, fontStretchText, always)

// stretchOf is a math function's percentage of the normal width, none
// below 0.
func (x *ctx) stretchOf(c Component) float32 {
	d, _ := parseDim(c)
	percent := d.Absolute(x.units(&d)).Resolve(100)

	return computed.Finite(max(percent, 0), math.MaxFloat32)
}

// fontStretchText is font-stretch as getComputedStyle writes it: a
// percentage of the normal width, keywords worked out.
func fontStretchText(s *computed.Computed) string {
	return decimal(s.Font.Stretch) + "%"
}
