package cascade

import (
	"testing"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
)

// The ancestors filter turns down a selector whose ancestor compounds name
// what no ancestor of the element has: the selectors are built in Go, nothing
// is parsed.
func TestAncestorsFilterTurnsDown(t *testing.T) {
	root := page(with(el(dom.Div, "side", "menu", "feature-a"), with(dom.NewNamedElement("custom-card"),
		el(dom.Span, "", "leaf"))))
	leaf := root.Children()[0].Children()[0].Children()[0].Children()[0]
	a := &ancestors{}
	for _, n := range []*dom.Node{root, root.Children()[0], root.Children()[0].Children()[0],
		root.Children()[0].Children()[0].Children()[0]} {
		a.push(n)
	}
	if a.top != leaf.Parent() {
		t.Fatal("the filter's top is not the leaf's parent")
	}
	leafClass := selector.Class("leaf")
	cases := []struct {
		sel   selector.Selector
		maybe bool
	}{
		{selector.Tag("html").Descendant(selector.Tag("body")).Descendant(leafClass), true},
		{selector.ID("side").Child(selector.Tag("custom-card")).Child(leafClass), true},
		{selector.Tag("div").Class("menu").Class("feature-a").Descendant(leafClass), true},
		{selector.Class("skin-night").Descendant(leafClass), false},
		{selector.ID("other").Descendant(leafClass), false},
		{selector.Tag("section").Descendant(leafClass), false},
		{selector.Tag("other-card").Descendant(leafClass), false},
		{selector.Class("menu").Class("skin-night").Descendant(leafClass), false},
		{selector.Class("skin-night").Next(leafClass), true},
		{selector.Class("skin-night").Descendant(selector.Class("x")).Next(leafClass), true},
		{selector.Any().Is(selector.Class("skin-night")).Descendant(leafClass), true},
	}
	for _, c := range cases {
		hs := ancestorHashes(c.sel)
		if got := a.mayHave(hs); got != c.maybe {
			t.Errorf("%s: maybe %v, want %v", c.sel, got, c.maybe)
		}
	}
	for range 3 {
		a.pop()
	}
	if a.mayHave(ancestorHashes(selector.ID("side").Descendant(leafClass))) {
		t.Error("an element popped is still filed")
	}
}

// A whole restyle with the ancestors filter computes the styles matching without
// it computes, on the typed article: every element's own style, its ::marker and
// its generated boxes.
func TestRestyleWholeKeepsStyles(t *testing.T) {
	root, tr, sheets := typedArticleStyled(4)
	laidOut(root)
	for range 2 {
		tr.stale = true
		tr.Compute(root, sheets)
	}

	filterAncestors = false
	defer func() { filterAncestors = true }()
	want, _, _ := typedArticleStyled(4)

	var got, wanted []*dom.Node
	dom.Walk(root, func(n *dom.Node) bool { got = append(got, n); return true })
	dom.Walk(want, func(n *dom.Node) bool { wanted = append(wanted, n); return true })
	if len(got) != len(wanted) {
		t.Fatalf("%d nodes, want %d", len(got), len(wanted))
	}
	checked := 0
	for i, n := range got {
		if n.IsText() {
			continue
		}
		a, b := dom.Data(n), dom.Data(wanted[i])
		if !a.Style.Equal(b.Style) {
			t.Errorf("%s: style differs from the one matched without the filter", nameOf(n))
		}
		if !a.Marker().Equal(b.Marker()) {
			t.Errorf("%s: ::marker differs", nameOf(n))
		}
		for _, g := range [][2]*dom.Node{{a.Before, b.Before}, {a.After, b.After}} {
			if (g[0] == nil) != (g[1] == nil) {
				t.Errorf("%s: a generated box is %v, want %v", nameOf(n), g[0] != nil, g[1] != nil)
			} else if g[0] != nil && !dom.Data(g[0]).Style.Equal(dom.Data(g[1]).Style) {
				t.Errorf("%s: a generated box's style differs", nameOf(n))
			}
		}
		checked++
	}
	if checked < 200 {
		t.Errorf("%d elements checked, want the whole article", checked)
	}
}

// typedArticleStyled is the typed article of sections, styled as a browser's
// Document styles it.
func typedArticleStyled(sections int) (*dom.Node, *Transitions, []*rules.Sheet) {
	root, sheet := typedArticle(sections)
	sheets := []*rules.Sheet{sheet}
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)

	return root, tr, sheets
}
