package css //nolint:testpackage // reads the restyle count

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// sameStyles reports the first element of a whose style differs from the
// one at its place in b, two trees of one shape.
func sameStyles(t *testing.T, a, b *dom.Node) {
	t.Helper()
	if a.IsText() {
		return
	}
	if !dom.Data(a).Style.Equal(dom.Data(b).Style) {
		t.Errorf("%s#%s.%v is styled otherwise than when styled whole", a.Tag(), a.ID(), a.Classes())
		return
	}
	ak, bk := a.Children(), b.Children()
	for i := range ak {
		sameStyles(t, ak[i], bk[i])
	}
}

// wideRows is wide, its rows marked data-row.
func wideRows(rows int) (*dom.Node, *dom.Node) {
	root, menu := wide(rows)
	for _, row := range menu.Children() {
		row.SetAttr("data-row", "")
	}
	return root, menu
}

func TestAClassChangeRestylesWhatItsSelectorsCanMatchAndStylesAsWhole(t *testing.T) {
	const rows = 300
	for _, c := range []struct {
		name, src string
		want      int
	}{
		{"nothing reads it above", ".open { background-color: #f00 } .row { color: #fff }", 1},
		{"its items", ".open .item { color: #f00 }", 1 + rows},
		{"its rows", ".open > div { background-color: #f00 }", 1 + rows},
		{"its rows, and what they hand down", ".open > div { color: #f00 }", 1 + 3*rows},
		{"a type", ".open span { color: #f00 }", 1 + 2*rows},
		{"every descendant", ".open * { opacity: 0.5 }", 1 + 3*rows},
		{"in an :is() above", ":is(.open, .shut) .item { color: #f00 }", 1 + rows},
		{"in a :not() and a :where() of the subject", ".item:not(.open *), .label:where(.open *) { color: #f00 }",
			1 + 2*rows},
		{"a subject named in an :is()", ".open :is(.item, b) { color: #f00 }", 1 + rows},
		{"a subject named in a :where() and an :is() of types", ".open :where(.label), .open :is(span) { color: #f00 }",
			1 + 2*rows},
		{"a subject an :is() names nothing in", ".open :is(:hover, .item) { color: #f00 }", 1 + 3*rows},
		{"a subject named by a pseudo-class alone", ".open :not(.item) { color: #f00 }", 1 + 3*rows},
		{"a subject named by an attribute no element has", ".open [data-x] { color: #f00 }", 1},
		{"a subject named by an attribute some have", ".open [data-row] { background-color: #f00 }", 1 + rows},
		{"a subject named by the class attribute", ".open [class*=it] { color: #f00 }", 1 + 3*rows},
		{"a subject named by an id attribute no element has", ".open [id=nothing] { color: #f00 }", 1},
		{"a subject named by a class attribute's word", ".open [class~=label] { color: #f00 }", 1 + rows},
		{"with a :has()", ".open:has(.item) .label { color: #f00 }", 1 + rows},
		{"what follows", ".open + p { background-color: #f00 }", 1 + 2},
		{"under what follows", ".open ~ p .item { color: #f00 }", 1 + rows + 2},
		{"nested", ".open { & .item { color: #f00 } }", 1 + rows},
		{"read as an attribute", "[class~=open] .item { color: #f00 }", 1 + 3*rows},
		{"read as a part of an attribute", "[class*=pen] .label, [class^=menu] .item { color: #f00 }", 1 + 3*rows},
		{"by a scope", "@scope (.open) { .item { color: #f00 } }", 1 + 3*rows},
		{"by a shadow tree's host", ":host(.open) .item, :host-context(.open) .label { color: #f00 }", 1},
	} {
		sheets := []*Sheet{sheet(t, c.src)}
		root, menu := wideRows(rows)
		tr := cascade.NewTransitions()
		tr.Compute(root, sheets)
		for _, class := range []string{"menu open", "menu"} {
			was := tr.Restyled()
			menu.SetAttr("class", class)
			tr.Compute(root, sheets)
			if got := tr.Restyled() - was; got != c.want {
				t.Errorf("%s, class %q: %d elements restyled, want %d", c.name, class, got, c.want)
			}
			whole, wholeMenu := wideRows(rows)
			wholeMenu.SetAttr("class", class)
			cascade.NewTransitions().Compute(whole, sheets)
			sameStyles(t, root, whole)
		}
	}
}
