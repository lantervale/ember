package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// AreaWord is where an element stands beside its anchor, along one axis: before it,
// level with it or after it, or over two or three of these. It is made by name:
// AreaBottom, AreaSpanRight.
type AreaWord = values.AreaWord

// The places beside an anchor, as CSS's position-area names them. A Span is level with
// the anchor and goes on to the side it names. A Self counts from the start of the
// element's own text, the others from its container's.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// AreaCenter is level with the anchor.
	AreaCenter = areaOf(computed.CenterTrack, values.AreaAnyAxis)
	// AreaSpanAll is the whole of the axis.
	AreaSpanAll = areaOf(computed.SpanAll, values.AreaAnyAxis)

	AreaLeft      = areaOf(computed.StartTrack, values.AreaXAxis)
	AreaRight     = areaOf(computed.EndTrack, values.AreaXAxis)
	AreaSpanLeft  = areaOf(computed.SpanStart, values.AreaXAxis)
	AreaSpanRight = areaOf(computed.SpanEnd, values.AreaXAxis)

	AreaTop        = areaOf(computed.StartTrack, values.AreaYAxis)
	AreaBottom     = areaOf(computed.EndTrack, values.AreaYAxis)
	AreaSpanTop    = areaOf(computed.SpanStart, values.AreaYAxis)
	AreaSpanBottom = areaOf(computed.SpanEnd, values.AreaYAxis)

	// The start and the end of either axis, by the place of the word: along the blocks
	// first, then along the lines.
	AreaStart         = flowArea(computed.StartTrack, values.AreaAnyAxis)
	AreaEnd           = flowArea(computed.EndTrack, values.AreaAnyAxis)
	AreaSpanStart     = flowArea(computed.SpanStart, values.AreaAnyAxis)
	AreaSpanEnd       = flowArea(computed.SpanEnd, values.AreaAnyAxis)
	AreaSelfStart     = selfArea(computed.StartTrack, values.AreaAnyAxis)
	AreaSelfEnd       = selfArea(computed.EndTrack, values.AreaAnyAxis)
	AreaSpanSelfStart = selfArea(computed.SpanStart, values.AreaAnyAxis)
	AreaSpanSelfEnd   = selfArea(computed.SpanEnd, values.AreaAnyAxis)

	// Along the lines of text, and across them.
	AreaInlineStart         = flowArea(computed.StartTrack, values.AreaInlineAxis)
	AreaInlineEnd           = flowArea(computed.EndTrack, values.AreaInlineAxis)
	AreaSpanInlineStart     = flowArea(computed.SpanStart, values.AreaInlineAxis)
	AreaSpanInlineEnd       = flowArea(computed.SpanEnd, values.AreaInlineAxis)
	AreaSelfInlineStart     = selfArea(computed.StartTrack, values.AreaInlineAxis)
	AreaSelfInlineEnd       = selfArea(computed.EndTrack, values.AreaInlineAxis)
	AreaSpanSelfInlineStart = selfArea(computed.SpanStart, values.AreaInlineAxis)
	AreaSpanSelfInlineEnd   = selfArea(computed.SpanEnd, values.AreaInlineAxis)

	AreaBlockStart         = flowArea(computed.StartTrack, values.AreaBlockAxis)
	AreaBlockEnd           = flowArea(computed.EndTrack, values.AreaBlockAxis)
	AreaSpanBlockStart     = flowArea(computed.SpanStart, values.AreaBlockAxis)
	AreaSpanBlockEnd       = flowArea(computed.SpanEnd, values.AreaBlockAxis)
	AreaSelfBlockStart     = selfArea(computed.StartTrack, values.AreaBlockAxis)
	AreaSelfBlockEnd       = selfArea(computed.EndTrack, values.AreaBlockAxis)
	AreaSpanSelfBlockStart = selfArea(computed.SpanStart, values.AreaBlockAxis)
	AreaSpanSelfBlockEnd   = selfArea(computed.SpanEnd, values.AreaBlockAxis)

	// Along the width and the height, from the side the text starts on.
	AreaXStart         = flowArea(computed.StartTrack, values.AreaXAxis)
	AreaXEnd           = flowArea(computed.EndTrack, values.AreaXAxis)
	AreaSpanXStart     = flowArea(computed.SpanStart, values.AreaXAxis)
	AreaSpanXEnd       = flowArea(computed.SpanEnd, values.AreaXAxis)
	AreaSelfXStart     = selfArea(computed.StartTrack, values.AreaXAxis)
	AreaSelfXEnd       = selfArea(computed.EndTrack, values.AreaXAxis)
	AreaSpanSelfXStart = selfArea(computed.SpanStart, values.AreaXAxis)
	AreaSpanSelfXEnd   = selfArea(computed.SpanEnd, values.AreaXAxis)

	AreaYStart         = flowArea(computed.StartTrack, values.AreaYAxis)
	AreaYEnd           = flowArea(computed.EndTrack, values.AreaYAxis)
	AreaSpanYStart     = flowArea(computed.SpanStart, values.AreaYAxis)
	AreaSpanYEnd       = flowArea(computed.SpanEnd, values.AreaYAxis)
	AreaSelfYStart     = selfArea(computed.StartTrack, values.AreaYAxis)
	AreaSelfYEnd       = selfArea(computed.EndTrack, values.AreaYAxis)
	AreaSpanSelfYStart = selfArea(computed.SpanStart, values.AreaYAxis)
	AreaSpanSelfYEnd   = selfArea(computed.SpanEnd, values.AreaYAxis)
)

// PositionArea is where an element stands beside its anchor, a word for each axis, in
// either order: PositionArea(AreaBottom, AreaSpanRight). Both words count the same way
// (AreaBlockStart goes with AreaInlineEnd, not with AreaRight), and AreaCenter and
// AreaSpanAll go with any.
//
//go:noinline
func PositionArea(a, b AreaWord) Declaration {
	area := values.Area{
		Count: 2,
		Words: [2]AreaWord{a, b},
	}

	return declare[values.Area](computed.PropPositionArea, area)
}

func areaOf(span computed.AreaSpan, axis values.AreaAxis) AreaWord {
	return AreaWord{
		Span: span,
		Axis: axis,
	}
}

// flowArea is areaOf counted from where the text of the container starts.
func flowArea(span computed.AreaSpan, axis values.AreaAxis) AreaWord {
	word := areaOf(span, axis)
	word.Logical = true

	return word
}

// selfArea is flowArea counted from where the element's own text starts.
func selfArea(span computed.AreaSpan, axis values.AreaAxis) AreaWord {
	word := flowArea(span, axis)
	word.Self = true

	return word
}
