package css

import (
	"slices"
	"strconv"
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// sheetPage is a page of n sections, each a heading and a list of items,
// and an aside: about 7n+3 elements, as a long article has.
func sheetPage(n int) *dom.Node {
	var kids []*dom.Node
	for i := range n {
		list := el(dom.Ul, "")
		for j := range 4 {
			list.Append(with(el(dom.Li, "", "item"), dom.NewText("item "+strconv.Itoa(j))))
		}
		classes := []string{"section"}
		if i == 2 {
			classes = append(classes, "grid", "on")
		}
		section := el(dom.Div, "s"+strconv.Itoa(i), classes...)
		if i == 2 {
			section.SetAttr("data-state", "on")
		}
		kids = append(kids, with(section, with(el(dom.H2, ""), dom.NewText("heading")), list))
	}
	kids = append(kids, with(el(dom.Aside, "side", "box"), with(el(dom.P, "", "note"), dom.NewText("aside"))))
	return page(kids...)
}

// elements are the elements under root, in tree order.
func elements(root *dom.Node) []*dom.Node {
	var all []*dom.Node
	dom.Walk(root, func(n *dom.Node) bool {
		if !n.IsText() {
			all = append(all, n)
		}
		return true
	})
	return all
}

// sheetChange computes a page with the sheets before, then with after
// through the same Transitions, as a document does when a page adds or
// removes a sheet. It fails t unless every element's style then is the
// one a page computed with after alone has, and reports how many
// elements the change restyled.
func sheetChange(t *testing.T, before, after []string) (int, int) {
	t.Helper()
	parse := func(srcs []string) []*Sheet {
		var out []*Sheet
		for _, src := range srcs {
			s, warns := Parse("t.css", src, Browser())
			if len(warns) > 0 {
				t.Fatalf("%s: %s", src, warnings(warns))
			}
			out = append(out, s)
		}
		return out
	}
	kept := map[string]*Sheet{}
	reuse := func(srcs []string) []*Sheet {
		out := parse(srcs)
		for i, src := range srcs {
			if s, ok := kept[src]; ok {
				out[i] = s
			}
			kept[src] = out[i]
		}
		return out
	}
	changed, fresh := sheetPage(12), sheetPage(12)
	tr := NewTransitions()
	tr.Compute(changed, reuse(before))
	from := tr.Restyled()
	tr.Compute(changed, reuse(after))
	restyled := tr.Restyled() - from

	full := NewTransitions()
	full.Compute(fresh, parse(after))
	got, want := elements(changed), elements(fresh)
	for i := range want {
		a, b := dom.Data(got[i]).Style, dom.Data(want[i]).Style
		if !a.Equal(b) {
			t.Errorf("%s#%s: the change computes another style than a page with its sheets from the start",
				got[i].TagName(), got[i].ID())
		}
		if g, w := len(slices.Collect(dom.Drawn(got[i]))), len(slices.Collect(dom.Drawn(want[i]))); g != w {
			t.Errorf("%s#%s: %d generated boxes, %d from the start", got[i].TagName(), got[i].ID(), g, w)
		}
	}
	return restyled, len(want)
}

const base = `.section { margin: 1px } .item { padding: 1px } h2 { font-size: 20px }`

// A sheet added or removed restyles only the elements its rules can
// match, and those whose styles hang on theirs: what a rule's subject,
// or a compound above or before it, names. Each comes out as a full
// restyle computes it.
func TestASheetChangeRestylesWhatItsRulesCanMatch(t *testing.T) {
	for _, c := range []struct {
		name   string
		before []string
		after  []string
		most   int
	}{
		{"a class", []string{base}, []string{base, `.box { margin: 2px }`}, 1},
		{"an id", []string{base}, []string{base, `#s3 { margin: 5px }`}, 1},
		{"inherited, so its subtree", []string{base}, []string{base, `#s2 { color: blue; font-size: 30px }`}, 13},
		{"a key above a universal subject", []string{base}, []string{base, `.grid * { box-sizing: border-box }`}, 13},
		{"a key above, child", []string{base}, []string{base, `.box > * { margin: 2px }`}, 2},
		{"a class above a tag subject, not every element of the tag", []string{base},
			[]string{base, `.box li { margin: 2px } .uls-menu h2 { margin: 3px }`}, 2},
		{"a sibling before a universal subject", []string{base}, []string{base, `.on ~ * { margin: 3px }`}, 70},
		{"a sibling before a keyed subject", []string{base}, []string{base, `.on + .section { margin: 4px }`}, 12},
		{"a pseudo-element of a key", []string{base}, []string{base, `.note::before { content: "a" }`}, 1},
		{"a sheet removed", []string{base, `.box { color: red }`}, []string{base}, 2},
		{"keyframes an element names", []string{base, `.note { animation: k 1s }`},
			[]string{base, `.note { animation: k 1s }`, `@keyframes k { to { opacity: 0 } }`}, 1},
		{":root, its own box", []string{base}, []string{base, `:root { margin: 2px }`}, 1},
		{"an attribute, by its name", []string{base}, []string{base, `[data-state="off"] { margin: 2px }`}, 1},
		{"an attribute the element keeps apart", []string{base}, []string{base, `[id="s3"] { margin: 5px }`}, 13},
		{"an :is() of classes", []string{base}, []string{base, `:is(.box, .note) { margin: 2px }`}, 2},
		{"a :where() above a tag subject", []string{base}, []string{base, `:where(.grid, .box) li { margin: 2px }`}, 9},
		{"a @container rule, by its selectors", []string{base, `.box { container-type: inline-size }`},
			[]string{base, `.box { container-type: inline-size }`, `@container (min-width: 10px) { .note { margin: 2px } }`}, 1},
		{"a @scope rule, by its selectors", []string{base}, []string{base, `@scope (.box) { p { margin: 2px } }`}, 1},
		{"a custom property of the root, its reader", []string{base, `.note { margin: var(--gap, 1px) }`},
			[]string{base, `.note { margin: var(--gap, 1px) }`, `:root { --gap: 3px }`}, 2},
		{"a :has(), by its subject", []string{base}, []string{base, `.section:has(.on) { color: red }`}, 18},
		{"a :has() above a tag subject", []string{base}, []string{base, `.section:has(.on) li { margin: 2px }`}, 12 * 7},
		{"a layer, the first", []string{base}, []string{base, `@layer a { .box { color: red } }`}, 2},
		{"a layer named after those there", []string{base, `@layer a { .box { color: red } }`},
			[]string{base, `@layer a { .box { color: red } }`, `@layer b { .note { margin: 2px } }`}, 1},
		{"a layer there, named again", []string{base, `@layer a { .box { color: red } }`},
			[]string{base, `@layer a { .box { color: red } }`, `@layer a { .note { margin: 2px } }`}, 1},
		{"a layered sheet removed", []string{base, `@layer a { .box { color: red } }`, `@layer b { .note { margin: 2px } }`},
			[]string{base, `@layer a { .box { color: red } }`}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			restyled, all := sheetChange(t, c.before, c.after)
			if restyled > c.most {
				t.Errorf("the change restyled %d of %d elements, %d at most", restyled, all, c.most)
			}
		})
	}
}

// What a sheet's rules reach beyond their keys restyles the whole page,
// as before: the cascade's order (a layer named before those there, a
// sheet moved), @import, fonts, registered properties, ::slotted() and
// ::part(), and a selector with no key at all, alone or among what an
// :is() holds.
func TestASheetChangeBeyondItsKeysRestylesTheWholePage(t *testing.T) {
	other := `.note { color: green }`
	for _, c := range []struct {
		name          string
		before, after []string
	}{
		{"a layer named before those there",
			[]string{base, `@layer a { .box { color: red } }`, `@layer b { .note { margin: 2px } }`},
			[]string{base, `@layer b, a;`, `@layer a { .box { color: red } }`, `@layer b { .note { margin: 2px } }`}},
		{"a layer removed that ordered those there", []string{base, `@layer b, a;`, `@layer a { .box { color: red } }`,
			`@layer b { .note { margin: 2px } }`},
			[]string{base, `@layer a { .box { color: red } }`, `@layer b { .note { margin: 2px } }`}},
		{"a font", []string{base}, []string{base, `@font-face { font-family: x; src: url(x.woff) } .box { color: red }`}},
		{"a registered property", []string{base},
			[]string{base, `@property --w { syntax: "<length>"; inherits: false; initial-value: 0px }`}},
		{"no key", []string{base}, []string{base, `* { margin: 1px }`}},
		{"a pseudo-element alone", []string{base}, []string{base, `::before { content: "a" }`}},
		{"an :is() holding no key", []string{base}, []string{base, `:is(.box, *) { margin: 1px }`}},
		{"a @scope rule on :scope", []string{base}, []string{base, `@scope (.box) { :scope { margin: 1px } }`}},
		{"sheets reordered", []string{base, other}, []string{other, base}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if restyled, all := sheetChange(t, c.before, c.after); restyled < all {
				t.Errorf("the change restyled %d of %d elements, not the whole page", restyled, all)
			}
		})
	}
}
