//ember:token-free
package css

import (
	"strconv"

	"github.com/lantervale/ember/internal/computed"
)

// minMaxSizeText writes a min or max size as getComputedStyle reads it,
// moving or still, so the two read alike: a calc-size() of a keyword as
// Chrome writes it, its length before the size's multiple; "" where a
// percentage or a kept calculation is in it.
func minMaxSizeText(get func(*computed.Computed) *computed.Length) func(*computed.Computed) string {
	return func(s *computed.Computed) string {
		l := *get(s)
		if !l.Sized || l.Kind == computed.Fixed {
			return lengthValue(l)
		}
		if l.IsPercent || computed.KeepsCalc(l) {
			return ""
		}
		basis := lengthValue(computed.Length{Kind: l.Kind})
		calculation := simplifyCalc(lineThroughSize(l.Px, l.Scale))

		return "calc-size(" + basis + ", " + calcText(calculation, true) + ")"
	}
}

// lineThroughSize is px and scale times the size of a calc-size(), as the calculation a
// sheet writes px + size * scale, so a moving size reads as the same one at rest.
func lineThroughSize(px, scale float32) *calcNode {
	length := &calcNode{kind: calcLeaf, num: shortest(px), unit: "px"}
	factor := &calcNode{kind: calcLeaf, num: shortest(scale)}
	size := &calcNode{kind: calcNamed, name: sizeWord}
	multiple := &calcNode{kind: calcProductNode, kids: []*calcNode{size, factor}}
	if scale == 1 {
		multiple = size
	}

	return &calcNode{kind: calcSumNode, kids: []*calcNode{length, multiple}}
}

// shortest is v as the number its shortest digits write, 1.3 and not 1.2999999523.
func shortest(v float32) float64 {
	digits := strconv.FormatFloat(float64(v), 'g', -1, 32)
	number, _ := strconv.ParseFloat(digits, 64)

	return number
}

func minWidthOf(c *computed.Computed) *computed.Length  { return &c.MinSize.Width }
func minHeightOf(c *computed.Computed) *computed.Length { return &c.MinSize.Height }
func maxWidthOf(c *computed.Computed) *computed.Length  { return &c.MaxSize.Width }
func maxHeightOf(c *computed.Computed) *computed.Length { return &c.MaxSize.Height }

var (
	_ = writes("min-width", minMaxSizeText(minWidthOf), always)
	_ = writes("min-height", minMaxSizeText(minHeightOf), always)
	_ = writes("max-width", minMaxSizeText(maxWidthOf), always)
	_ = writes("max-height", minMaxSizeText(maxHeightOf), always)
)
