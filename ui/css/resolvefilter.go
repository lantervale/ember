//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

// resolveFilters is a list of filter functions on the element.
func (x *ctx) resolveFilters(list []specifiedFilter) []computed.Filter {
	if list == nil {
		return nil
	}

	out := make([]computed.Filter, len(list))
	for i, f := range list {
		out[i] = x.resolveFilter(f)
	}

	return out
}

// resolveFilter is one filter function on the element: its amount worked
// out in its kind's shape, 1 when none is written, blur, hue-rotate and
// url() 0.
func (x *ctx) resolveFilter(s specifiedFilter) computed.Filter {
	f := computed.Filter{Kind: s.kind, Amount: 1, Ref: s.ref}
	switch s.kind {
	case computed.Blur:
		f.Amount = 0
		if s.given {
			f.Amount = x.resolveLength(s.length).Px
		}
	case computed.HueRotate:
		f.Amount = 0
		if s.given {
			f.Amount = float32(x.resolveAngle(s.amount))
		}
	case computed.DropShadow:
		f.Amount = 0
		f.Shadow = x.resolveShadow(s.shadow)
		f.Shadow.Spread = 0
	case computed.Grayscale, computed.Invert, computed.OpacityFilter, computed.Sepia:
		if s.given {
			f.Amount = min(x.resolveNumber(s.amount), 1)
		}
	case computed.Brightness, computed.Contrast, computed.Saturate:
		if s.given {
			f.Amount = x.resolveNumber(s.amount)
		}
	case computed.FilterURL:
		f.Amount = 0
	}

	return f
}

// resolveAngle is an angle in degrees on the element, its math worked out.
func (x *ctx) resolveAngle(d Dim) float64 {
	return float64(computed.Finite(d.Absolute(x.units(&d)).Resolve(0), math.MaxFloat32))
}
