package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
)

// The discrete longhands of grids, flex containers, the box alignment
// and multi-column containers, written from the style they show while an
// animation, or a transition allowed to be discrete, flips them: the
// value they show, not the one declared.

var (
	_ = writes("align-items", alignedBy(alignItemsOf), whileMoving)
	_ = writes("align-self", alignedBy(alignSelfOf), whileMoving)
	_ = writes("align-content", alignedBy(alignContentOf), whileMoving)
	_ = writes("justify-items", alignedBy(justifyItemsOf), whileMoving)
	_ = writes("justify-self", alignedBy(justifySelfOf), whileMoving)
	_ = writes("flex-direction", flexDirectionText, whileMoving)
	_ = writes(propFlexWrap, flexWrapOfStyle, whileMoving)
	_ = writes("column-fill", columnFillText, whileMoving)
	_ = writes("column-span", columnSpanText, whileMoving)
	_ = writes("column-rule-style", columnRuleStyleText, whileMoving)
	_ = writes("grid-auto-flow", gridAutoFlowText, whileMoving)
	_ = writes("grid-auto-columns", autoTracksText(autoColumnsOf), always)
	_ = writes("grid-auto-rows", autoTracksText(autoRowsOf), always)
	_ = writes("grid-column-start", gridLineOf(columnStartOf), whileMoving)
	_ = writes("grid-column-end", gridLineOf(columnEndOf), whileMoving)
	_ = writes("grid-row-start", gridLineOf(rowStartOf), whileMoving)
	_ = writes("grid-row-end", gridLineOf(rowEndOf), whileMoving)
)

func alignItemsOf(s *style.Computed) style.Align { return s.AlignItems }

func alignSelfOf(s *style.Computed) style.Align { return s.AlignSelf }

func alignContentOf(s *style.Computed) style.Align { return s.AlignContent }

func justifyItemsOf(s *style.Computed) style.Align { return s.JustifyItems }

func justifySelfOf(s *style.Computed) style.Align { return s.JustifySelf }

func autoColumnsOf(s *style.Computed) []style.Track { return s.AutoColumns }

func autoRowsOf(s *style.Computed) []style.Track { return s.AutoRows }

func columnStartOf(s *style.Computed) style.GridLine { return s.Column[0] }

func columnEndOf(s *style.Computed) style.GridLine { return s.Column[1] }

func rowStartOf(s *style.Computed) style.GridLine { return s.Row[0] }

func rowEndOf(s *style.Computed) style.GridLine { return s.Row[1] }

//nolint:gochecknoglobals // lookup tables
var (
	alignNames = map[style.Align]string{
		style.AlignNormal: kwNormal, style.AlignAuto: kwAuto, style.AlignStretch: kwStretch,
		style.AlignStart: kwStart, style.AlignEnd: kwEnd, style.AlignFlexStart: kwFlexStart,
		style.AlignFlexEnd: kwFlexEnd, style.AlignCenter: kwCenter, style.AlignBaseline: kwBaseline,
		style.AlignSpaceBetween: kwSpaceBetween, style.AlignSpaceAround: kwSpaceAround,
		style.AlignSpaceEvenly: kwSpaceEvenly, style.AlignAnchorCenter: kwAnchorCenter,
		style.AlignLastBaseline: "last " + kwBaseline,
	}
	flexDirectionNames = map[style.FlexDirection]string{
		style.Row: kwRow, style.RowReverse: "row-reverse",
		style.Column: kwColumn, style.ColumnReverse: "column-reverse",
	}
	ruleStyleNames = func() map[style.BorderStyle]string {
		names := make(map[style.BorderStyle]string, len(borderStyles))
		for name, s := range borderStyles {
			names[s] = name
		}
		names[style.BorderNone] = kwNone
		return names
	}()
	gridFlowNames = map[style.GridFlow]string{
		style.FlowRow: kwRow, style.FlowColumn: kwColumn,
		style.FlowRowDense: "dense", style.FlowColumnDense: kwColumn + " dense",
	}
)

// alignedBy writes the alignment get reads as getComputedStyle does
// (alignComputed): its overflow position, then its keyword.
func alignedBy(get func(s *style.Computed) style.Align) func(s *style.Computed) string {
	return func(s *style.Computed) string {
		return alignComputed(alignText(get(s)))
	}
}

// alignText is an alignment as written: safe or unsafe, then its
// keyword, a start or an end on its own side or the line's left one.
func alignText(a style.Align) string {
	var words []string
	switch {
	case a.Safe():
		words = append(words, "safe")
	case a.Unsafe():
		words = append(words, "unsafe")
	}
	words = append(words, alignKeyword(a))
	return strings.Join(words, " ")
}

func alignKeyword(a style.Align) string {
	position := a.Position()
	if position != style.AlignStart && position != style.AlignEnd {
		return alignNames[position]
	}
	sides := [2]string{kwStart, kwEnd}
	switch {
	case a.OwnSide():
		sides = [2]string{kwSelfStart, kwSelfEnd}
	case a.LineSide():
		sides = [2]string{kwLeft, kwRight}
	}
	if position == style.AlignEnd {
		return sides[1]
	}
	return sides[0]
}

func flexDirectionText(s *style.Computed) string { return flexDirectionNames[s.Direction] }

func flexWrapOfStyle(s *style.Computed) string { return flexWrapText[s.Wrap] }

func columnRuleStyleText(s *style.Computed) string { return ruleStyleNames[s.ColumnRuleStyle] }

func gridAutoFlowText(s *style.Computed) string { return gridFlowNames[s.Flow] }

func columnFillText(s *style.Computed) string {
	if s.ColumnFillAuto {
		return kwAuto
	}
	return kwBalance
}

func columnSpanText(s *style.Computed) string {
	if s.ColumnSpanAll {
		return kwAll
	}
	return kwNone
}

// autoTracksText writes the implicit tracks get reads, one by one, auto for none.
func autoTracksText(get func(s *style.Computed) []style.Track) func(s *style.Computed) string {
	return func(s *style.Computed) string {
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
func gridLineOf(get func(s *style.Computed) style.GridLine) func(s *style.Computed) string {
	return func(s *style.Computed) string {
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
