package css

import (
	"errors"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const propFontSizeAdjust = "font-size-adjust"

var _ = writes(propFontSizeAdjust, fontSizeAdjustText, always)

const kwFromFont = "from-font"

//nolint:gochecknoglobals // the keywords of font-size-adjust's metrics
var fontMetrics = map[string]computed.FontMetric{
	"ex-height":  computed.ExHeight,
	"cap-height": computed.CapHeight,
	"ch-width":   computed.ChWidth,
	"ic-width":   computed.IcWidth,
	"ic-height":  computed.IcHeight,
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
func (x *ctx) fontSizeAdjust(v []Component) computed.FontSizeAdjust {
	if isWord(v[0], kwNone) {
		return computed.FontSizeAdjust{}
	}
	adjust := computed.FontSizeAdjust{Set: true}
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
func (x *ctx) fontRatio(metric computed.FontMetric) float32 {
	size := x.c.Font.Size
	if size <= 0 {
		return 0
	}
	units := x.env.fontUnits(x.c.Font)
	measure := map[computed.FontMetric]float32{
		computed.ExHeight:  units.Ex,
		computed.CapHeight: units.Cap,
		computed.ChWidth:   units.Ch,
		computed.IcWidth:   units.Ic,
		computed.IcHeight:  units.Ic,
	}[metric]

	return measure / size
}

// sizeAdjusts interpolate and add the numbers of one metric; none, or
// two metrics, flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var sizeAdjusts = interp[computed.FontSizeAdjust]{
	lerp: func(a, b computed.FontSizeAdjust, t float32) (computed.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return a, false
		}
		a.Value = max(lerpf(a.Value, b.Value, t), 0)
		return a, true
	},
	equal: same[computed.FontSizeAdjust],
	add: func(a, b computed.FontSizeAdjust, _ bool) (computed.FontSizeAdjust, bool) {
		if !a.Set || !b.Set || a.Metric != b.Metric {
			return b, false
		}
		a.Value += b.Value
		return a, true
	},
}

// fontSizeAdjustText is font-size-adjust as getComputedStyle writes it,
// ex-height unsaid.
func fontSizeAdjustText(s *computed.Computed) string {
	adjust := s.SizeAdjust
	if !adjust.Set {
		return kwNone
	}
	value := decimal(adjust.Value)
	if adjust.Metric == computed.ExHeight {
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
