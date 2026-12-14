package layout //nolint:testpackage // tests the pairing of a ruby's children, unexported

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
		pair := [2]string{base, ann}
		out = append(out, pair)
	}

	return out
}

func TestARubysBasesPairWithItsAnnotationsInTurn(t *testing.T) {
	rt := func(s string) *dom.Node {
		return el(dom.Span, rubyPart(style.RubyText), text(s))
	}
	rb := func(s string) *dom.Node {
		return el(dom.Span, nil, text(s))
	}
	for _, c := range []struct {
		name     string
		children []*dom.Node
		want     [][2]string
	}{
		{
			name:     "each base before its annotation",
			children: []*dom.Node{text("漢"), rt("かん"), text("字"), rt("じ")},
			want:     [][2]string{{"漢", "かん"}, {"字", "じ"}},
		},
		{
			name:     "an inline element is base content, as an rb is in Chrome",
			children: []*dom.Node{rb("a"), rb("b"), rt("A"), rt("B")},
			want:     [][2]string{{"ab", "A"}, {"", "B"}},
		},
		{
			name:     "a base after the last annotation has none",
			children: []*dom.Node{text("a"), rt("A"), text("b")},
			want:     [][2]string{{"a", "A"}, {"b", "-"}},
		},
		{
			name:     "white space alone makes no base; round a base it stays, its line dropping it at its ends",
			children: []*dom.Node{text(" "), rb("a"), text("\n "), rt("A"), text(" ")},
			want:     [][2]string{{" a\n ", "A"}},
		},
		{
			name:     "the spaces of a base are its own",
			children: []*dom.Node{text("x y"), rt("X")},
			want:     [][2]string{{"x y", "X"}},
		},
	} {
		got := pairsOf(c.children...)
		assert.Equal(t, c.want, got, c.name)
	}
}
