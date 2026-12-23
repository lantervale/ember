//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

var (
	_ = writes("filter", filterText, always)
	_ = writes("backdrop-filter", backdropFilterText, always)
)

func filterText(s *computed.Computed) string { return filtersText(s.Filters) }

func backdropFilterText(s *computed.Computed) string { return filtersText(s.BackdropFilters) }

// filtersText is a filter list as getComputedStyle writes it: blur() in
// pixels, hue-rotate() in degrees, a drop-shadow()'s colour first, the
// others as numbers; "" for a list holding a url(), read as declared.
func filtersText(list []computed.Filter) string {
	if len(list) == 0 {
		return kwNone
	}
	written := make([]string, len(list))
	for i, f := range list {
		text := filterFunctionText(f)
		if text == "" {
			return ""
		}
		written[i] = text
	}
	return strings.Join(written, " ")
}

func filterFunctionText(f computed.Filter) string {
	name := filterName(f.Kind)
	switch f.Kind {
	case computed.FilterURL:
		return ""
	case computed.Blur:
		return name + "(" + decimal(f.Amount) + "px)"
	case computed.HueRotate:
		return name + "(" + decimal(f.Amount) + "deg)"
	case computed.DropShadow:
		return name + "(" + dropShadowArgs(f.Shadow) + ")"
	case computed.Brightness, computed.Contrast, computed.Grayscale, computed.Invert, computed.OpacityFilter,
		computed.Saturate,
		computed.Sepia:
	}
	return name + "(" + decimal(f.Amount) + ")"
}

func filterName(kind computed.FilterKind) string {
	for name, k := range filterKinds {
		if k == kind {
			return name
		}
	}
	return ""
}

// dropShadowArgs are a drop-shadow()'s colour, then its offsets and its
// blur radius in pixels.
func dropShadowArgs(sh computed.Shadow) string {
	write := colourOf(func(*computed.Computed) color.Color { return sh.Color })
	parts := []string{
		write(nil),
		decimal(sh.X) + "px",
		decimal(sh.Y) + "px",
		decimal(sh.Blur) + "px",
	}
	return strings.Join(parts, " ")
}
