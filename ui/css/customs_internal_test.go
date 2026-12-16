package css

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
)

// customDecl is the declaration of name in s's first rule.
func customDecl(t *testing.T, s *Sheet, name string) *Declaration {
	t.Helper()
	for i := range s.Rules {
		for j := range s.Rules[i].Decls {
			if d := &s.Rules[i].Decls[j]; d.Name == name {
				return d
			}
		}
	}
	t.Fatalf("no declaration of %s", name)
	return nil
}

// A custom property written plain (no var() to substitute) gives its
// text once, kept on the declaration every element matched reads; one
// written with a var() is worked out for each element.
func TestACustomPropertyWrittenPlainKeepsItsTextOnTheDeclaration(t *testing.T) {
	one := with(el(dom.Div, "", "a"), dom.NewText("one"))
	two := with(el(dom.Div, "", "a"), dom.NewText("two"))
	root := page(one, two)
	s := sheet(t, `
.a {
	--x: 1px solid red;
	--y: var(--x);
	border: var(--y);
}
`)
	tr := NewTransitions()
	tr.Compute(root, []*Sheet{s})

	x, y := customDecl(t, s, "--x"), customDecl(t, s, "--y")
	if !x.texted || x.text != "1px solid red" {
		t.Errorf("--x: texted %v, text %q", x.texted, x.text)
	}
	if y.texted {
		t.Error("--y, written with a var(), has a text kept")
	}
	for _, n := range []*dom.Node{one, two} {
		if v := styleOf(n).Vars["--x"]; v != "1px solid red" {
			t.Errorf("%s: --x is %q", describe(n), v)
		}
		if v := styleOf(n).Vars["--y"]; v != "1px solid red" {
			t.Errorf("%s: --y is %q", describe(n), v)
		}
		if styleOf(n).BorderWidth.Top != 1 || styleOf(n).BorderColor.Top != hex("#f00") {
			t.Errorf("%s: the border does not read the custom properties", describe(n))
		}
	}
}

// A style attribute's text is parsed once for every element and restyle
// that carries it; its warnings are each element's, every time.
func TestAStyleAttributeIsParsedOnceForItsText(t *testing.T) {
	one := with(el(dom.Div, "one"), dom.NewText("one"))
	two := with(el(dom.Div, "two"), dom.NewText("two"))
	for _, n := range []*dom.Node{one, two} {
		n.SetAttr("style", "color: #0f0; bogus: 1")
	}
	root := page(one, two)
	tr := NewTransitions()
	warns := tr.Compute(root, nil)

	if got := len(tr.inlines.parsed); got != 1 {
		t.Errorf("%d texts parsed, want 1", got)
	}
	if len(warns) != 2 {
		t.Errorf("%d warnings, want one for each element", len(warns))
	}
	for _, n := range []*dom.Node{one, two} {
		if styleOf(n).Color != hex("#0f0") {
			t.Errorf("%s: the style attribute is not read", describe(n))
		}
	}

	two.SetAttr("style", "color: #00f")
	warns = tr.Compute(root, nil)

	if got := len(tr.inlines.parsed); got != 2 {
		t.Errorf("%d texts parsed after a change, want 2", got)
	}
	if len(warns) != 0 {
		t.Errorf("%d warnings for the one element restyled, want none", len(warns))
	}
	if styleOf(two).Color != hex("#00f") || styleOf(one).Color != hex("#0f0") {
		t.Error("the changed attribute is not read, or the other's is lost")
	}
}

// The shared custom property maps give every element the custom
// properties computing its own does: on the article, and on a page of
// var() chains, a registered property, attr() and inherit in custom
// values, styled once and after a change.
func TestSharedCustomPropertyMapsComputeTheSameValues(t *testing.T) {
	twoWays(t, &varsCacheOff, "the custom property maps shared and not",
		func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
			page, sheet := article(6)
			root, _ := pageOf(t, page)
			s, warns := Parse("article.css", sheet)
			if len(warns) > 0 {
				t.Fatal(warnings(warns))
			}
			return root, []*Sheet{s}, func(tr *Transitions) {
				root.AddClass("skin-night")
				tr.Compute(root, []*Sheet{s})
			}
		})
	twoWays(t, &varsCacheOff, "the custom property maps shared and not",
		func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
			items := make([]*dom.Node, 0, 4)
			for i := range 4 {
				item := with(el(dom.Li, "", "item"), dom.NewText("x"))
				item.SetAttr("data-n", []string{"1", "2", "2", "3"}[i])
				items = append(items, item)
			}
			list := with(el(dom.Ul, "list"), items...)
			root := page(list)
			sheets := []*Sheet{sheet(t, `
@property --size {
	syntax: "<length>";
	inherits: true;
	initial-value: 0px;
}

#list {
	--base: 4px;
	--tone: #f00;
}

.item {
	--step: calc(var(--base) * 2);
	--size: 1em;
	--n: attr(data-n type(<number>));
	--kept: inherit;
	--chain: var(--step) var(--tone);
	padding: var(--step);
	width: calc(var(--n) * 10px);
	border: 1px solid var(--tone);
	margin: var(--size);
}

#list.on .item {
	--tone: #0f0;
}
`)}
			return root, sheets, func(tr *Transitions) {
				list.AddClass("on")
				tr.Compute(root, sheets)
			}
		})
}

// Elements setting the same custom properties under one parent hold one
// map; one whose value reads the element (attr()) or a registered
// property holds its own.
func TestElementsSettingTheSameCustomPropertiesHoldOneMap(t *testing.T) {
	item := func(classes ...string) *dom.Node {
		return with(el(dom.Li, "", append([]string{"item"}, classes...)...), dom.NewText("x"))
	}
	a, b, read, registered := item(), item(), item("read"), item("sized")
	read.SetAttr("data-n", "7")
	list := with(el(dom.Ul, "list"), a, b, read, registered)
	// A lang of their own keeps the items out of the style cache, so
	// each computes its custom properties.
	for _, n := range []*dom.Node{a, b, read, registered} {
		n.SetAttr("lang", "en")
	}
	_, tr := cachedPage(t, `
@property --size {
	syntax: "<length>";
	inherits: false;
	initial-value: 0px;
}

#list {
	--base: 4px;
}

.item {
	--step: calc(var(--base) * 2);
}

.read {
	--n: attr(data-n type(<number>));
}

.sized {
	--size: 2em;
}
`, list)

	if mapIdentity(styleOf(a).Vars) != mapIdentity(styleOf(b).Vars) {
		t.Error("the two items alike hold two maps")
	}
	if mapIdentity(styleOf(read).Vars) == mapIdentity(styleOf(a).Vars) {
		t.Error("the item reading attr() shares a map")
	}
	if mapIdentity(styleOf(registered).Vars) == mapIdentity(styleOf(a).Vars) {
		t.Error("the item of a registered property shares a map")
	}
	// An unregistered property keeps its calc() as written; a registered
	// one computes.
	if styleOf(a).Vars["--step"] != "calc(4px * 2)" || styleOf(read).Vars["--n"] != "7" ||
		styleOf(registered).Vars["--size"] != "32px" {
		t.Errorf("values: %q %q %q", styleOf(a).Vars["--step"], styleOf(read).Vars["--n"], styleOf(registered).Vars["--size"])
	}
	if tr.vars.hits != 1 {
		t.Errorf("%d maps shared, want 1", tr.vars.hits)
	}
}
