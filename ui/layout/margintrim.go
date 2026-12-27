package layout

import (
	"math"
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// marginTrim is what margin-trim takes off the margins of a block's children: at its
// start those that meet its content's top, at its end those of the child endFrom, the
// last one with a height of its own, and of the empty ones after it.
type marginTrim struct {
	start   bool
	endFrom int
}

// noTrim trims nothing.
func noTrim() marginTrim { return marginTrim{endFrom: math.MaxInt} }

// trimOf is the trim of a block of style st, whose end meets one trimmed further out
// where endMeets is set. laid lays the children out with the trim given, to tell which
// stand at the end.
func trimOf(st *computed.Computed, endMeets bool, laid func(trial marginTrim) []*blockItem) marginTrim {
	trim := noTrim()
	trim.start = st.MarginTrim.Has(computed.TrimMarginStart)
	if !endMeets && !st.MarginTrim.Has(computed.TrimMarginEnd) {
		return trim
	}
	endFrom := -1
	for i, it := range laid(trim) {
		inFlow := !outOfFlow(it.position) && it.float == computed.FloatNone
		if inFlow && !it.collapsesThrough {
			endFrom = i
		}
	}
	trim.endFrom = endFrom

	return trim
}

// trimOfPart is what of margin-trim holds for part i of a multi-column container of style
// st: its start for the first part with content in the flow, its end for the last.
func trimOfPart(st *computed.Computed, parts []columnPart, i int) computed.MarginTrim {
	trim := st.MarginTrim
	if trim == 0 {
		return trim
	}
	if slices.ContainsFunc(parts[:i], columnPart.flows) {
		trim &^= computed.TrimMarginStart
	}
	if slices.ContainsFunc(parts[i+1:], columnPart.flows) {
		trim &^= computed.TrimMarginEnd
	}

	return trim
}

// at is the edges trimmed of child i, which stands at the block's start where atStart is
// set.
func (t marginTrim) at(i int, atStart bool) trimmedEdges {
	return trimmedEdges{
		start: t.start && atStart || i > t.endFrom,
		end:   i >= t.endFrom,
	}
}

// trimmedEdges are the edges of a child that lose their margins, its own and those of the
// blocks in it that collapse with them.
type trimmedEdges struct {
	start, end bool
}

func (e trimmedEdges) margin(m rect) rect {
	if e.start {
		m.t = 0
	}
	if e.end {
		m.b = 0
	}

	return m
}

func (e trimmedEdges) output(out output) output {
	if e.start {
		out.topMargin = marginSet{}
	}
	if e.end {
		out.bottomMargin = marginSet{}
	}

	return out
}
