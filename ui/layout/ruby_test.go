package layout //nolint:testpackage // tests the pairing of a ruby's children, unexported

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

func rubyPart(part computed.RubyPart) func(*computed.Computed) {
	return func(st *computed.Computed) {
		st.Ruby = part
		if part == computed.RubyText {
			st.Display = computed.Block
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
		return el(dom.Rt, rubyPart(computed.RubyText), text(s))
	}
	rb := func(s string) *dom.Node {
		return el(dom.Rb, nil, text(s))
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
			name:     "an rb is the content it holds, as in Chrome",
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

func TestOnlyContentHoldingATabbedRubyColumnLooksForItsColumnsLeads(t *testing.T) {
	preRuby := func(st *computed.Computed) {
		st.Ruby = computed.RubyRoot
		st.WhiteSpace = computed.Pre
	}
	plain := el(dom.P, width(200), text("H\tH"))
	tabbed := el(dom.P, width(200),
		text("H"),
		el(dom.Ruby, preRuby,
			text("\t"),
			el(dom.Rt, rubyPart(computed.RubyText), text("z")),
		),
	)
	nodes := laidNodes(el(dom.Div, block, plain, tabbed), 200)

	c := nodes[plain].inline
	assert.False(t, c.tabbed, "plain text holds no ruby column")
	assert.True(t, nodes[tabbed].inline.tabbed, "a ruby whose base holds a tab")

	past := line{
		from: 0,
		to:   len(c.pieces) + 1,
	}
	moved := (&tree{}).leadColumns(c, []line{past}, def(200), size{200, none})
	assert.False(t, moved, "its lines are never walked: one reaching past its pieces is not read")
}

func TestARubyOnTheFirstLineIsLaidOutInItsStyle(t *testing.T) {
	ruby := func() *dom.Node {
		return el(dom.Ruby, func(st *computed.Computed) { st.Ruby = computed.RubyRoot },
			text("base"),
			el(dom.Rt, rubyPart(computed.RubyText), text("an")),
		)
	}
	under := func(n *dom.Node) {
		line := dom.Data(n).Style.Clone()
		line.RubyPosition = computed.RubyUnder
		dom.Data(n).SetFirstLine(line)
	}
	first, second := ruby(), ruby()
	paragraph := el(dom.P, width(60), first, text(" "), second)
	under(paragraph)
	under(first)
	under(second)

	c := laidNodes(el(dom.Div, block, paragraph), 600)[paragraph].inline
	columns := map[*dom.Node]*node{}
	for _, r := range c.runs {
		if r.atomic != nil {
			columns[r.atomic.node.column.ruby] = r.atomic.node
		}
	}

	annotationBelow := func(n *node) bool {
		return n.kids[0].final.location.y > n.kids[1].final.location.y
	}
	assert.True(t, columns[first].column.onFirst)
	assert.True(t, annotationBelow(columns[first]), "the first line's ruby-position: under")
	assert.False(t, columns[second].column.onFirst)
	assert.False(t, annotationBelow(columns[second]), "the second line's keeps its own")
}

func TestTheBaseOfARubyTakesTheFirstLinesStyle(t *testing.T) {
	base := text("base")
	ruby := el(dom.Ruby, rubyPart(computed.RubyRoot), base, el(dom.Rt, rubyPart(computed.RubyText), text("an")))
	paragraph := el(dom.P, width(200), text("foo "), ruby)
	red := color.Color{R: 1, A: 1}
	for _, n := range []*dom.Node{paragraph, ruby} {
		line := dom.Data(n).Style.Clone()
		line.Color = red
		dom.Data(n).SetFirstLine(line)
	}

	tr := lay(el(dom.Div, block, paragraph), 600)

	fragment := fragmentOf(tr.Of[paragraph], "base")
	require.NotNil(t, fragment)
	require.NotNil(t, fragment.Style, "it stands on a line a ::first-line styles")
	assert.Equal(t, red, fragment.Style.Color)
}

// fragmentOf is the first fragment of the text under b, nil for none.
func fragmentOf(b *box.Box, text string) *box.Fragment {
	for i := range b.Lines {
		if b.Lines[i].Text == text {
			return &b.Lines[i]
		}
	}
	for _, child := range b.Children {
		if found := fragmentOf(child, text); found != nil {
			return found
		}
	}

	return nil
}

func TestAnAnnotationIsAsWideAsItsTextWhateverContainsIt(t *testing.T) {
	contained := map[string]func(*computed.Computed){
		"size":               func(st *computed.Computed) { st.Contain = computed.ContainSize },
		"inline-size":        func(st *computed.Computed) { st.Contain = computed.ContainInlineSize },
		"a size container":   func(st *computed.Computed) { st.ContainerType = computed.ContainerSize },
		"content-visibility": func(st *computed.Computed) { st.ContentVisibility = computed.ContentHidden },
	}
	for name, style := range contained {
		t.Run(name, func(t *testing.T) {
			annotation := el(dom.Rt, rubyPart(computed.RubyText), text("annot"))
			style(dom.Data(annotation).Style)
			ruby := el(dom.Ruby, rubyPart(computed.RubyRoot), text("b"), annotation)

			tr := lay(el(dom.Div, block, el(dom.P, width(200), ruby)), 600)

			assert.InDelta(t, 50, tr.Of[annotation].Size.X, 0)
			assert.InDelta(t, 50, tr.Of[ruby].Size.X, 0, "and its column with it")
		})
	}
}
