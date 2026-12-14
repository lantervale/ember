package css

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
)

// styledArticle is article's page of sections styled by a browser's
// Document, its sheet's warnings failing t.
func styledArticle(t *testing.T, sections int) (*dom.Node, *Transitions, []*Sheet) {
	t.Helper()
	page, sheet := article(sections)
	root, _ := pageOf(t, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		t.Fatal(warnings(warns))
	}
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, []*Sheet{s})
	return root, tr, []*Sheet{s}
}

// TestRestyleWholeKeepsStyles restyles an article whole, twice, with the
// ancestors filter, and holds every element's style and those of its
// ::before, ::after and ::marker to the same page styled once without it:
// the filter turns down no selector that matches, and a style worked out
// over a dropped one (restyler.spare) is the one worked out afresh.
func TestRestyleWholeKeepsStyles(t *testing.T) {
	root, tr, sheets := styledArticle(t, 4)
	laidOut(root)
	for range 2 {
		tr.stale = true
		tr.Compute(root, sheets)
	}

	filterAncestors = false
	defer func() { filterAncestors = true }()
	want, _, _ := styledArticle(t, 4)

	var got, wanted []*dom.Node
	root.Walk(func(n *dom.Node) bool { got = append(got, n); return true })
	want.Walk(func(n *dom.Node) bool { wanted = append(wanted, n); return true })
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
			t.Errorf("%s: style differs from the one matched without the filter", describe(n))
		}
		if !a.Marker.Equal(b.Marker) {
			t.Errorf("%s: ::marker differs", describe(n))
		}
		for _, g := range [][2]*dom.Node{{a.Before, b.Before}, {a.After, b.After}} {
			if (g[0] == nil) != (g[1] == nil) {
				t.Errorf("%s: a generated box is %v, want %v", describe(n), g[0] != nil, g[1] != nil)
			} else if g[0] != nil && !dom.Data(g[0]).Style.Equal(dom.Data(g[1]).Style) {
				t.Errorf("%s: a generated box's style differs", describe(n))
			}
		}
		checked++
	}
	if checked < 400 {
		t.Fatalf("only %d elements checked", checked)
	}
}

// TestAncestorsFilterTurnsDown has the filter turn down the selectors
// naming an ancestor the page has not, and only those.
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
	cases := []struct {
		sel   string
		maybe bool
	}{
		{"html body .leaf", true},
		{"#side > custom-card > .leaf", true},
		{"div.menu.feature-a .leaf", true},
		{".skin-night .leaf", false},
		{"#other .leaf", false},
		{"section .leaf", false},
		{"other-card .leaf", false},
		{".menu.skin-night .leaf", false},
		{".skin-night + .leaf", true},
		{".skin-night .x + .leaf", true},
		{":is(.skin-night) .leaf", true},
	}
	for _, c := range cases {
		hs := ancestorHashes(mustSelector(t, c.sel))
		if got := a.mayHave(hs); got != c.maybe {
			t.Errorf("%q: maybe %v, want %v", c.sel, got, c.maybe)
		}
	}
	for range 3 {
		a.pop()
	}
	if a.mayHave(ancestorHashes(mustSelector(t, "#side .leaf"))) {
		t.Error("an element popped is still filed")
	}
}
