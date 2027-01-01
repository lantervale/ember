package paint //nolint:testpackage // white-box: builds box trees by hand, as the painter's other tests

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

const lineHigh = 20

// linesOf is a text run of the lines [from, to), 20 points each, whose line at the view's top is
// top; every seventh is an ellipsis's, in its block's style.
func linesOf(from, to, top int, st *computed.Computed) *box.Box {
	run := text(0, -float32(top*lineHigh), "", st)
	run.Lines = nil
	for i := from; i < to; i++ {
		words := fmt.Sprintf("line %d", i)
		run.Lines = append(run.Lines, box.Fragment{
			Text:     words,
			Rect:     geom.Rect{Y: float32(i * lineHigh), W: 80, H: lineHigh},
			Baseline: float32(i*lineHigh + 15),
			Ellipsis: st.WordSpacing.Px == 1 && i%7 == 0,
		})
	}

	return run
}

// shownOf is what a view of 400 by 300 points shows of run, the line picked of its lines selected,
// and how much was drawn for it.
func shownOf(run *box.Box, picked int) ([]string, int) {
	r := newRecorder()
	view := geom.Rect{W: 400, H: 300}
	part := Selected{Line: picked, Rect: geom.Rect{W: 30, H: lineHigh, Y: run.Lines[picked].Rect.Y}}
	f := Frame{Selection: chosen{parts: map[*box.Box][]Selected{run: {part}}}}
	Paint(r, tree(el(0, 0, 400, 300, nil, run)), Viewport(view), Each(&f))

	var shown []string
	for _, o := range r.ops {
		at := o.Rect
		if o.Kind == "text" {
			at = geom.Rect{X: o.At.X, Y: o.At.Y - lineHigh, W: 80, H: lineHigh}
		}
		if overlaps(at, view) {
			shown = append(shown, fmt.Sprintf("%s %v", o, o.Color))
		}
	}

	return shown, len(r.ops)
}

// TestALongTextDrawsTheLinesInViewAlone scrolls a text of 2,000 lines to its middle: what shows is
// what a text of the 60 lines round it, which is painted whole, shows there.
func TestALongTextDrawsTheLinesInViewAlone(t *testing.T) {
	const lines, top = 2000, 1000
	for name, edit := range map[string]func(*computed.Computed){
		"plain":         func(*computed.Computed) {},
		"with ellipses": func(s *computed.Computed) { s.WordSpacing = computed.Spacing{Px: 1} },
		"shadowed": func(s *computed.Computed) {
			s.TextShadows = []computed.Shadow{{X: 1, Y: 90, Color: red}}
		},
		"shadowed where selected": func(s *computed.Computed) {
			s.SelectionShadows, s.HasSelectionShadows = []computed.Shadow{{X: 1, Y: -70, Color: red}}, true
		},
		"underlined": func(s *computed.Computed) {
			s.Decorations = []computed.Decoration{decoration(computed.Underline, red)}
		},
	} {
		t.Run(name, func(t *testing.T) {
			st := computed.Initial()
			edit(st)

			some, _ := shownOf(linesOf(top-20, top+40, top, st), 20+2)
			all, drawn := shownOf(linesOf(0, lines, top, st), top+2)

			require.NotEmpty(t, some)
			assert.Equal(t, some, all)
			assert.Less(t, drawn, 200, "for %d lines", lines)
		})
	}
}
