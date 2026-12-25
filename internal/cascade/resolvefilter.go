package cascade

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveFilters is a list of filter functions on the element.
func (x *ctx) resolveFilters(list []values.Filter) []computed.Filter {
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
// url() 0, held to its range.
func (x *ctx) resolveFilter(s values.Filter) computed.Filter {
	f := computed.Filter{Kind: s.Kind, Amount: 1, Ref: s.Ref}
	switch s.Kind {
	case computed.Blur:
		f.Amount = 0
		if s.Given {
			f.Amount = x.resolveLength(s.Length).Px
		}
	case computed.HueRotate:
		f.Amount = 0
		if s.Given {
			f.Amount = float32(x.resolveAngle(s.Amount))
		}
	case computed.DropShadow:
		f.Amount = 0
		f.Shadow = x.resolveShadow(s.Shadow)
		f.Shadow.Spread = 0
	case computed.Grayscale, computed.Invert, computed.OpacityFilter, computed.Sepia:
		if s.Given {
			f.Amount = x.resolveNumber(s.Amount)
		}
	case computed.Brightness, computed.Contrast, computed.Saturate:
		if s.Given {
			f.Amount = x.resolveNumber(s.Amount)
		}
	case computed.FilterURL:
		f.Amount = 0
	}

	return clampedFilter(f)
}

// resolveAngle is an angle in degrees on the element, its math worked out.
func (x *ctx) resolveAngle(d values.Dim) float64 {
	return float64(computed.Finite(d.Absolute(x.Units(&d)).Resolve(0), math.MaxFloat32))
}
