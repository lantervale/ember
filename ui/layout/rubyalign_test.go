package layout //nolint:testpackage // lays a tree out on the tests' own fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Each start is Chrome 158's, of a base whose characters are 20 wide under an annotation
// 200 wide, but for right to left, where Chrome leaves both ends on one side.
func TestRubyAlignPlacesABaseInAColumnWiderThanIt(t *testing.T) {
	left, justify := computed.Left, computed.Justify
	around, between := computed.RubySpaceAround, computed.RubySpaceBetween
	for _, c := range []struct {
		base  string
		align computed.RubyAlign
		block computed.TextAlign
		dir   computed.Direction
		want  []float32
	}{
		{"漢字仮", around, left, computed.LTR, []float32{23.33, 90, 156.67}},
		{"漢字仮", between, left, computed.LTR, []float32{0, 90, 180}},
		{"漢字仮", computed.RubyCenter, left, computed.LTR, []float32{70, 90, 110}},
		{"漢字仮", computed.RubyStart, left, computed.LTR, []float32{0, 20, 40}},
		{"漢字仮", around, justify, computed.LTR, []float32{0, 66.67, 133.33}},
		{"漢字仮", between, justify, computed.LTR, []float32{0, 90, 180}},
		{"漢字仮", computed.RubyCenter, justify, computed.LTR, []float32{70, 90, 110}},
		{"漢", around, left, computed.LTR, []float32{90}},
		{"ab", around, left, computed.LTR, []float32{80, 100}},
		{"ab", between, left, computed.LTR, []float32{80, 100}},
		{"ab", around, justify, computed.LTR, []float32{0, 20}},
		{"漢字仮", computed.RubyStart, left, computed.RTL, []float32{140, 160, 180}},
		{"漢字仮", around, left, computed.RTL, []float32{23.33, 90, 156.67}},
	} {
		got := baseStarts(t, c.base, c.block, func(st *computed.Computed) {
			st.RubyAlign = c.align
			st.Dir = c.dir
		})
		assert.InDeltaSlice(t, c.want, got, 0.05, "%+v", c)
	}
}

// baseStarts is where each character of base starts in its column, 200 wide, in a block of
// text-align side.
func baseStarts(t *testing.T, base string, side computed.TextAlign, style func(*computed.Computed)) []float32 {
	t.Helper()
	annotation := el(dom.Rt, rubyPart(computed.RubyText), el(dom.Span, func(st *computed.Computed) {
		inlineBlock(st)
		st.Size.Width = computed.Px(200)
	}))
	content := text(base)
	ruby := el(dom.Ruby, func(st *computed.Computed) {
		style(st)
		st.Ruby = computed.RubyRoot
		st.Font.Size = 20
	}, content, annotation)
	paragraph := el(dom.P, func(st *computed.Computed) {
		width(600)(st)
		st.TextAlign = side
	}, ruby)
	tree := lay(el(dom.Div, block, paragraph), 600)

	column := tree.Of[annotation].Rect().X
	start := tree.Of[content].Rect().X - column

	var starts []float32
	for _, fragment := range tree.Of[content].Lines {
		at := start + fragment.Rect.X
		for i := range fragment.Text {
			starts = append(starts, at)
			at += 20
			for _, spacing := range fragment.Spacing {
				if spacing.At == i {
					at += spacing.Space
				}
			}
		}
	}
	require.NotEmpty(t, starts)

	return starts
}
