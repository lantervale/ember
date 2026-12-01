package css

import (
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/style"
)

var (
	_ = writes("filter", filterText, always)
	_ = writes("backdrop-filter", backdropFilterText, always)
)

func filterText(s *style.Computed) string { return filtersText(s.Filters) }

func backdropFilterText(s *style.Computed) string { return filtersText(s.BackdropFilters) }

// filtersText is a filter list as getComputedStyle writes it: blur() in
// pixels, hue-rotate() in degrees, a drop-shadow()'s colour first, the
// others as numbers; "" for a list holding a url(), read as declared.
func filtersText(list []style.Filter) string {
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

func filterFunctionText(f style.Filter) string {
	name := filterName(f.Kind)
	switch f.Kind {
	case style.FilterURL:
		return ""
	case style.Blur:
		return name + "(" + decimal(f.Amount) + "px)"
	case style.HueRotate:
		return name + "(" + decimal(f.Amount) + "deg)"
	case style.DropShadow:
		return name + "(" + dropShadowArgs(f.Shadow) + ")"
	case style.Brightness, style.Contrast, style.Grayscale, style.Invert, style.OpacityFilter, style.Saturate,
		style.Sepia:
	}
	return name + "(" + decimal(f.Amount) + ")"
}

func filterName(kind style.FilterKind) string {
	for name, k := range filterKinds {
		if k == kind {
			return name
		}
	}
	return ""
}

// dropShadowArgs are a drop-shadow()'s colour, then its offsets and its
// blur radius in pixels.
func dropShadowArgs(sh style.Shadow) string {
	write := colourOf(func(*style.Computed) color.Color { return sh.Color })
	parts := []string{
		write(nil),
		decimal(sh.X) + "px",
		decimal(sh.Y) + "px",
		decimal(sh.Blur) + "px",
	}
	return strings.Join(parts, " ")
}
