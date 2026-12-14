package layout //nolint:testpackage // tests the pairing of a ruby's children, unexported

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

func rubyPart(part style.RubyPart) func(*style.Computed) {
	return func(st *style.Computed) {
		st.Ruby = part
		if part == style.RubyText {
			st.Display = style.Block
		}
	}
}

// pairsOf is the text of each base and annotation of the pairs of a
// ruby holding children: a base's texts and its elements' joined, "-" for
// an annotation it has none of.
func pairsOf(children ...*dom.Node) [][2]string {
	var items []item
	for _, c := range children {
		if c.IsText() {
			items = append(items, item{text: c})
			continue
		}
		items = append(items, item{element: c})
	}
	var out [][2]string
	for _, p := range rubyPairs(items) {
		base := ""
		for _, it := range p.base {
			if it.text != nil {
				base += it.text.Text()
				continue
			}
			base += it.element.Children()[0].Text()
		}
		ann := "-"
		if p.annotation != nil {
			ann = p.annotation.Children()[0].Text()
		}
		out = append(out, [2]string{base, ann})
	}
	return out
}

func TestARubysBasesPairWithItsAnnotationsInTurn(t *testing.T) {
	rt := func(s string) *dom.Node { return el(dom.Span, rubyPart(style.RubyText), text(s)) }
	rb := func(s string) *dom.Node { return el(dom.Span, nil, text(s)) }

	assert.Equal(t, [][2]string{{"漢", "かん"}, {"字", "じ"}},
		pairsOf(text("漢"), rt("かん"), text("字"), rt("じ")), "each base before its annotation")
	assert.Equal(t, [][2]string{{"ab", "A"}, {"", "B"}},
		pairsOf(rb("a"), rb("b"), rt("A"), rt("B")), "an inline element is base content, as an rb is in Chrome")
	assert.Equal(t, [][2]string{{"a", "A"}, {"b", "-"}},
		pairsOf(text("a"), rt("A"), text("b")), "a base after the last annotation has none")
	assert.Equal(t, [][2]string{{" a\n ", "A"}},
		pairsOf(text(" "), rb("a"), text("\n "), rt("A"), text(" ")),
		"white space alone makes no base; round a base it stays, its line dropping it at its ends")
	require.Equal(t, [][2]string{{"x y", "X"}}, pairsOf(text("x y"), rt("X")), "the spaces of a base are its own")
}
