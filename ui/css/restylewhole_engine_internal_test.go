package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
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
