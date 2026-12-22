package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propAlignmentBaseline = "alignment-baseline"
	propDominantBaseline  = "dominant-baseline"
	propBaselineSource    = "baseline-source"
	propBaselineShift     = "baseline-shift"
)

var (
	_ = writes(propAlignmentBaseline, func(s *computed.Computed) string { return s.Baseline.Alignment }, always)
	_ = writes(propDominantBaseline, func(s *computed.Computed) string { return s.DominantBaseline }, always)
	_ = writes(propBaselineSource, func(s *computed.Computed) string { return s.Baseline.Source }, always)
	_ = writes(propBaselineShift, baselineShiftText, always)
)

//nolint:gochecknoglobals // the keywords of the baseline properties
var (
	baselineWords = []string{"text-bottom", kwAlphabetic, "ideographic", kwMiddle, "central", "mathematical",
		"hanging", "text-top"}
	alignmentBaselineWords = append([]string{kwBaseline}, baselineWords...)
	dominantBaselineWords  = append([]string{kwAuto}, baselineWords...)
	baselineSourceWords    = []string{kwAuto, "first", "last"}
	baselineShiftWords     = []string{"sub", "super", kwTop, kwCenter, kwBottom}
)

// baselineShiftOf is baseline-shift's computed value: its keyword, or
// its length with the percentage kept.
func baselineShiftOf(x *ctx, v []Component) computed.BaselineShift {
	if v[0].Kind == Ident {
		word := strings.ToLower(v[0].Text)
		return computed.BaselineShift{Word: word}
	}

	return computed.BaselineShift{Length: x.length(v[0])}
}

// baselineShiftMoving moves a length as lengths do, and adds lengths;
// a keyword flips.
//
//nolint:gochecknoglobals // an interpolation, fixed
var baselineShiftMoving = interp[computed.BaselineShift]{
	lerp: func(a, b computed.BaselineShift, t float32) (computed.BaselineShift, bool) {
		if a.Word != "" || b.Word != "" {
			return a, false
		}
		moved, ok := anyLength.lerp(a.Length, b.Length, t)

		return computed.BaselineShift{Length: moved}, ok
	},
	equal: same[computed.BaselineShift],
	add: func(a, b computed.BaselineShift, accumulate bool) (computed.BaselineShift, bool) {
		if a.Word != "" || b.Word != "" {
			return a, false
		}
		sum, ok := anyLength.add(a.Length, b.Length, accumulate)

		return computed.BaselineShift{Length: sum}, ok
	},
}

// baselineShiftText is baseline-shift as getComputedStyle writes it.
func baselineShiftText(s *computed.Computed) string {
	shift := s.Baseline.Shift
	if shift.Word != "" {
		return shift.Word
	}

	return lengthValue(shift.Length)
}
