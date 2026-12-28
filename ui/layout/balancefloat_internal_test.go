package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// sideBox is a float w wide and h high on the left.
func sideBox(w, h float32) *dom.Node {
	return el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.Float = computed.FloatLeft
		st.Size.Width = computed.Px(w)
		st.Size.Height = computed.Px(h)
	})
}

func TestBalanceEvensTheLinesBesideAFloat(t *testing.T) {
	t.Parallel()

	const content = "aa bb cc dd ee ff gg hh ii jj kk"
	larger := func(st *computed.Computed) { st.LineHeight = computed.LineHeight{Px: 40} }
	raised := func(st *computed.Computed) { st.VerticalAlign = computed.AlignSuper }
	level := func(st *computed.Computed) { st.VerticalAlign = computed.AlignLength }
	small := func(st *computed.Computed) {
		st.Display = computed.InlineBlock
		st.Size.Width = computed.Px(5)
		st.Size.Height = computed.Px(5)
	}
	greedy := []string{"aa bb cc dd ee", "ff gg hh ii jj", "kk ll"}
	for _, c := range []struct {
		name    string
		content []*dom.Node
		want    []string
	}{
		{
			"beside the first lines",
			[]*dom.Node{sideBox(50, 20), text(content)},
			[]string{"aa bb cc", "dd ee ff", "gg hh ii jj kk"},
		},
		{
			"beside all lines",
			[]*dom.Node{sideBox(50, 90), text(content + " ll")},
			[]string{"aa bb cc dd", "ee ff gg hh", "ii jj kk ll"},
		},
		{
			"beside two floats, one longer than the other",
			[]*dom.Node{sideBox(20, 20), sideBox(50, 10), text(content)},
			[]string{"aa bb cc dd", "ee ff gg hh ii jj", "kk"},
		},
		{
			"a taller line",
			[]*dom.Node{sideBox(50, 20), text(content), el(dom.Span, larger, text(" ll"))},
			greedy,
		},
		{
			"a raised part",
			[]*dom.Node{sideBox(50, 20), text(content), el(dom.Span, raised, text(" ll"))},
			greedy,
		},
		{
			"a part aligned by a length of none",
			[]*dom.Node{sideBox(50, 20), text(content), el(dom.Span, level, text(" ll"))},
			greedy,
		},
		{
			"an inline block no higher than the text",
			[]*dom.Node{sideBox(50, 20), text(content + " "), el(dom.Span, small)},
			[]string{"aa bb cc dd ee", "ff gg hh ii jj", "kk"},
		},
		{
			"a float after text",
			[]*dom.Node{text("aa"), sideBox(50, 20), text(content[2:] + " ll")},
			greedy,
		},
	} {
		p := el(dom.P, wrapped(200, computed.WrapBalance), c.content...)
		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, spaceless(rows(tr.Of[p])), c.name)
	}
}

func TestBalanceKeepsLinesAWordTooWideBesideAFloatPushedBelowIt(t *testing.T) {
	t.Parallel()
	p := el(dom.P, wrapped(100, computed.WrapBalance), sideBox(50, 30), text("aa bb ccccccc dd ee ff"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, []string{"aa bb", "ccccccc dd", "ee ff"}, spaceless(rows(tr.Of[p])))
}

func TestBalanceEvensTheLinesOfABlockBelowAFloat(t *testing.T) {
	t.Parallel()
	above := el(dom.P, width(200), text("aa"))
	p := el(dom.P, wrapped(150, computed.WrapBalance), text("aa bb cc dd ee ff gg hh"))
	few := el(dom.P, wrapped(150, computed.WrapBalance), text("aaaaaa bbbbbb cc"))

	tr := lay(el(dom.Div, block, sideBox(50, 10), above, p, few), 300)

	assert.Equal(t, []string{"aa bb cc dd", "ee ff gg hh"}, spaceless(rows(tr.Of[p])))
	assert.Equal(t, []string{"aaaaaa", "bbbbbb cc"}, spaceless(rows(tr.Of[few])), "bisected")
}
