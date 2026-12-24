package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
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
			t.Errorf("%s: style differs from the one matched without the filter", nameOf(n))
		}
		if !a.Marker.Equal(b.Marker) {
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
	if checked < 400 {
		t.Fatalf("only %d elements checked", checked)
	}
}

// TestAWholeRestyleIsNamedByItsCause has Compute name each restyle of the
// whole tree by what asked for it, media turning a rule on beyond what
// its keys reach (a keyed rule restyles its reach alone, #768), a property
// registered, the first cause when several ask before one Compute, and
// hands them over once; the first styling of a tree is no restyle.
func TestAWholeRestyleIsNamedByItsCause(t *testing.T) {
	p := el(dom.P, "p")
	root := page(p)
	sheets := []*Sheet{sheet(t, `@media (min-width: 500px) { * { position: relative } }`)}
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); wholes != nil {
		t.Fatalf("the first styling is no restyle: %v", wholes)
	}

	tr.SetMedia(Media{Width: 600, Height: 300})
	tr.Compute(root, sheets)
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); len(wholes) != 1 || wholes[0] != WholeMedia {
		t.Errorf("a rule beyond its keys going on with the media: %v", wholes)
	}
	if wholes := tr.WholeRestyles(); wholes != nil {
		t.Errorf("taken once: %v", wholes)
	}

	err := DefineProperty(tr, PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "0px"})
	if err != nil {
		t.Fatal(err)
	}
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); len(wholes) != 1 || wholes[0] != WholeProperty {
		t.Errorf("the first cause names a restyle asked twice: %v", wholes)
	}
}
