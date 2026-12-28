//ember:token-free
package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// The discrete longhands of grids, flex containers, the box alignment
// and multi-column containers, written from the style they show while an
// animation, or a transition allowed to be discrete, flips them: the
// value they show, not the one declared.

var (
	_ = writes(computed.PropAlignItems, alignedBy(alignItemsOf), whileMoving)
	_ = writes("align-self", alignedBy(alignSelfOf), whileMoving)
	_ = writes("align-content", alignedBy(alignContentOf), whileMoving)
	_ = writes("justify-items", alignedBy(justifyItemsOf), whileMoving)
	_ = writes("justify-self", alignedBy(justifySelfOf), whileMoving)
	_ = writes("flex-direction", flexDirectionText, whileMoving)
	_ = writes(computed.PropFlexWrap, flexWrapOfStyle, whileMoving)
	_ = writes("column-fill", columnFillText, whileMoving)
	_ = writes("column-span", columnSpanText, whileMoving)
	_ = writes("column-rule-style", columnRuleStyleText, whileMoving)
	_ = writes("grid-auto-flow", gridAutoFlowText, whileMoving)
	_ = writes("grid-auto-columns", autoTracksText(autoColumnsOf), always)
	_ = writes("grid-auto-rows", autoTracksText(autoRowsOf), always)
	_ = writes("grid-column-start", gridLineOf(columnStartOf), always)
	_ = writes("grid-column-end", gridLineOf(columnEndOf), always)
	_ = writes("grid-row-start", gridLineOf(rowStartOf), always)
	_ = writes("grid-row-end", gridLineOf(rowEndOf), always)
)

func alignItemsOf(s *computed.Computed) computed.Align { return s.AlignItems }

func alignSelfOf(s *computed.Computed) computed.Align { return s.AlignSelf }

func alignContentOf(s *computed.Computed) computed.Align { return s.AlignContent }

func justifyItemsOf(s *computed.Computed) computed.Align { return s.JustifyItems }

func justifySelfOf(s *computed.Computed) computed.Align { return s.JustifySelf }

func autoColumnsOf(s *computed.Computed) []computed.Track { return s.AutoColumns }

func autoRowsOf(s *computed.Computed) []computed.Track { return s.AutoRows }

func columnStartOf(s *computed.Computed) computed.GridLine { return s.Column[0] }

func columnEndOf(s *computed.Computed) computed.GridLine { return s.Column[1] }

func rowStartOf(s *computed.Computed) computed.GridLine { return s.Row[0] }

func rowEndOf(s *computed.Computed) computed.GridLine { return s.Row[1] }

//nolint:gochecknoglobals // lookup tables
var (
	alignNames = map[computed.Align]string{
		computed.AlignNormal: kwNormal, computed.AlignAuto: kwAuto, computed.AlignStretch: kwStretch,
		computed.AlignStart: kwStart, computed.AlignEnd: kwEnd, computed.AlignFlexStart: kwFlexStart,
		computed.AlignFlexEnd: kwFlexEnd, computed.AlignCenter: kwCenter, computed.AlignBaseline: kwBaseline,
		computed.AlignSpaceBetween: kwSpaceBetween, computed.AlignSpaceAround: kwSpaceAround,
		computed.AlignSpaceEvenly: kwSpaceEvenly, computed.AlignAnchorCenter: kwAnchorCenter,
		computed.AlignLastBaseline: "last " + kwBaseline,
	}
	flexDirectionNames = map[computed.FlexDirection]string{
		computed.Row: kwRow, computed.RowReverse: "row-reverse",
		computed.Column: kwColumn, computed.ColumnReverse: "column-reverse",
	}
	ruleStyleNames = func() map[computed.BorderStyle]string {
		names := make(map[computed.BorderStyle]string, len(borderStyles))
		for name, s := range borderStyles {
			names[s] = name
		}
		names[computed.BorderNone] = kwNone
		return names
	}()
	gridFlowNames = map[computed.GridFlow]string{
		computed.FlowRow: kwRow, computed.FlowColumn: kwColumn,
		computed.FlowRowDense: "dense", computed.FlowColumnDense: kwColumn + " dense",
	}
)

// alignedBy writes the alignment get reads as getComputedStyle does
// (alignComputed): its overflow position, then its keyword.
func alignedBy(get func(s *computed.Computed) computed.Align) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		return alignComputed(alignText(get(s)))
	}
}

// alignText is an alignment as written: safe or unsafe, then its
// keyword, a start or an end on its own side or the line's left one.
func alignText(a computed.Align) string {
	var words []string
	switch {
	case a.Position() == computed.AlignAnchorCenter:
		// Chrome heeds its overflow position and does not tell it
	case a.Safe():
		words = append(words, "safe")
	case a.Unsafe():
		words = append(words, "unsafe")
	}
	words = append(words, alignKeyword(a))
	return strings.Join(words, " ")
}

func alignKeyword(a computed.Align) string {
	position := a.Position()
	if position != computed.AlignStart && position != computed.AlignEnd {
		return alignNames[position]
	}
	sides := [2]string{kwStart, kwEnd}
	switch {
	case a.OwnSide():
		sides = [2]string{kwSelfStart, kwSelfEnd}
	case a.LineSide():
		sides = [2]string{kwLeft, kwRight}
	}
	if position == computed.AlignEnd {
		return sides[1]
	}
	return sides[0]
}

func flexDirectionText(s *computed.Computed) string { return flexDirectionNames[s.Direction] }

func flexWrapOfStyle(s *computed.Computed) string { return flexWrapText[s.Wrap] }

func columnRuleStyleText(s *computed.Computed) string { return ruleStyleNames[s.ColumnRuleStyle] }

func gridAutoFlowText(s *computed.Computed) string { return gridFlowNames[s.Flow] }

func columnFillText(s *computed.Computed) string {
	if s.ColumnFillAuto {
		return kwAuto
	}
	return kwBalance
}

func columnSpanText(s *computed.Computed) string {
	if s.ColumnSpanAll {
		return kwAll
	}
	return kwNone
}

// autoTracksText writes the implicit tracks get reads, one by one, auto for none.
func autoTracksText(get func(s *computed.Computed) []computed.Track) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		tracks := get(s)
		if len(tracks) == 0 {
			return kwAuto
		}

		words := make([]string, len(tracks))
		for i, track := range tracks {
			words[i] = trackText(track)
		}
		return strings.Join(words, " ")
	}
}

// gridLineOf writes the grid line get reads: auto, or span, its number
// and its name, span 1 left out before a name.
func gridLineOf(get func(s *computed.Computed) computed.GridLine) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		line := get(s)
		if line.IsAuto() {
			return kwAuto
		}

		var words []string
		number := line.Line
		if line.Span > 0 {
			words = append(words, "span")
			number = line.Span
		}
		spanOne := line.Span == 1 && line.Name != ""
		if number != 0 && !spanOne {
			words = append(words, strconv.Itoa(number))
		}
		if line.Name != "" {
			words = append(words, line.Name)
		}
		return strings.Join(words, " ")
	}
}
