package css

import (
	"errors"
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

const propFontSizeAdjust = "font-size-adjust"

var _ = writes(propFontSizeAdjust, fontSizeAdjustText, always)

const kwFromFont = "from-font"

//nolint:gochecknoglobals // the keywords of font-size-adjust's metrics
var fontMetrics = map[string]style.FontMetric{
	"ex-height":  style.ExHeight,
	"cap-height": style.CapHeight,
	"ch-width":   style.ChWidth,
	"ic-width":   style.IcWidth,
	"ic-height":  style.IcHeight,
}

var errSizeAdjust = errors.New("expected none, or a metric then from-font or a number")

// checkFontSizeAdjust takes none, or a metric, ex-height unsaid, then
// from-font or a number not below 0.
func checkFontSizeAdjust(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	if len(v) == 2 {
		if _, ok := fontMetrics[lowerWord(v[0])]; !ok {
			return errSizeAdjust
		}
		v = v[1:]
	}
	if len(v) != 1 {
		return errSizeAdjust
	}
	if isWord(v[0], kwFromFont) {
		return nil
	}

	return number(v[0])
}

func lowerWord(c Component) string {
	if c.Kind != Ident {
		return ""
	}

	return strings.ToLower(c.Text)
}

// fontSizeAdjust is the value v computes to: from-font is the ratio of
// the metric to the size in the element's font, a number at least 0.
func (x *ctx) fontSizeAdjust(v []Component) style.FontSizeAdjust {
	if isWord(v[0], kwNone) {
		return style.FontSizeAdjust{}
	}
	adjust := style.FontSizeAdjust{Set: true}
	if len(v) == 2 {
		adjust.Metric = fontMetrics[lowerWord(v[0])]
		v = v[1:]
	}
	if isWord(v[0], kwFromFont) {
		adjust.Value = x.fontRatio(adjust.Metric)
		return adjust
	}
	adjust.Value = max(x.num(v[0]), 0)

	return adjust
}

// fontRatio is metric over the size of the element's font.
func (x *ctx) fontRatio(metric style.FontMetric) float32 {
	size := x.c.Font.Size
	if size <= 0 {
		return 0
	}
	units := x.env.fontUnits(x.c.Font)
	measure := map[style.FontMetric]float32{
		style.ExHeight:  units.Ex,
		style.CapHeight: units.Cap,
		style.ChWidth:   units.Ch,
		style.IcWidth:   units.Ic,
		style.IcHeight:  units.Ic,
	}[metric]

	return measure / size
}

// sizeAdjusts interpolate and add the numbers of one metric; none, or
// two metrics, flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var sizeAdjusts = interp[style.FontSizeAdjust]{
	lerp: func(a, b style.FontSizeAdjust, t float32) (style.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return a, false
		}
		a.Value = max(lerpf(a.Value, b.Value, t), 0)
		return a, true
	},
	equal: same[style.FontSizeAdjust],
	add: func(a, b style.FontSizeAdjust, _ bool) (style.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return b, false
		}
		a.Value += b.Value
		return a, true
	},
}

// fontSizeAdjustText is font-size-adjust as getComputedStyle writes it,
// ex-height unsaid.
func fontSizeAdjustText(s *style.Computed) string {
	adjust := s.SizeAdjust
	if !adjust.Set {
		return kwNone
	}
	value := decimal(adjust.Value)
	if adjust.Metric == style.ExHeight {
		return value
	}
	for name, metric := range fontMetrics {
		if metric == adjust.Metric {
			return name + " " + value
		}
	}

	return value
}

var _ = specifiedForm(propFontSizeAdjust, fontSizeAdjustForm)

// fontSizeAdjustForm is a specified font-size-adjust as Chrome
// serializes it: ex-height, the default, unsaid.
func fontSizeAdjustForm(v []Component) string {
	given := items(v)
	if len(given) == 2 && lowerWord(given[0]) == "ex-height" {
		return specified("", given[1:])
	}

	return specified("", v)
}
