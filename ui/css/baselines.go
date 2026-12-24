//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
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

// baselineShiftText is baseline-shift as getComputedStyle writes it.
func baselineShiftText(s *computed.Computed) string {
	shift := s.Baseline.Shift
	if shift.Word != "" {
		return shift.Word
	}

	return lengthValue(shift.Length)
}
