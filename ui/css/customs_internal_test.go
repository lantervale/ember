package css

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/testpages"
)

// customDecl is the declaration of name in s's first rule.
func customDecl(t *testing.T, s *Sheet, name string) *Declaration {
	t.Helper()
	for i := range s.Rules {
		for j := range s.Rules[i].Declarations() {
			if d := &s.Rules[i].Declarations()[j]; d.Name() == name {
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
	tr := cascade.NewTransitions()
	tr.Compute(root, []*Sheet{s})

	x, y := customDecl(t, s, "--x"), customDecl(t, s, "--y")
	if !sourceOf(x).hasComputed || sourceOf(x).computed != "1px solid red" {
		t.Errorf("--x: kept %v, value %v", sourceOf(x).hasComputed, sourceOf(x).computed)
	}
	if sourceOf(y).hasComputed {
		t.Error("--y, written with a var(), has a value kept")
	}
	for _, n := range []*dom.Node{one, two} {
		if v := customTextOf(styleOf(n), "--x"); v != "1px solid red" {
			t.Errorf("%s: --x is %q", nameOf(n), v)
		}
		if v := customTextOf(styleOf(n), "--y"); v != "1px solid red" {
			t.Errorf("%s: --y is %q", nameOf(n), v)
		}
		if styleOf(n).BorderWidth.Top != 1 || styleOf(n).BorderColor.Top != hex("#f00") {
			t.Errorf("%s: the border does not read the custom properties", nameOf(n))
		}
	}
}

// The shared custom property maps give every element the custom properties a
// Transitions that shared nothing computes: on the article under another skin.
func TestSharedCustomPropertyMapsComputeWhatAFreshRestyleDoes(t *testing.T) {
	page, sheet := testpages.Article(6)
	root, _ := testpages.Built(t, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		t.Fatal(warnings(warns))
	}
	sheets := []*Sheet{s}
	tr := browserTransitions()
	tr.Compute(root, sheets)
	sameAsFresh(t, root, sheets)

	root.AddClass("skin-night")
	tr.Compute(root, sheets)

	sameAsFresh(t, root, sheets)
}

// So do the registered, inherited and element-asked custom properties of a list
// whose tone changes.
func TestSharedCustomPropertyMapsOfAListComputeWhatAFreshRestyleDoes(t *testing.T) {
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
	tr := browserTransitions()
	tr.Compute(root, sheets)
	sameAsFresh(t, root, sheets)

	list.AddClass("on")
	tr.Compute(root, sheets)

	sameAsFresh(t, root, sheets)
}

// So do the substituted values, shared or each item's own, on a page of every
// kind of substitution: in shorthands and longhands, fallbacks, env(), if(),
// attr(), sibling-index(), a custom function, a sibling whose custom property
// differs and one whose style attribute sets it.
func TestSharedSubstitutedValuesComputeWhatAFreshRestyleDoes(t *testing.T) {
	items := make([]*dom.Node, 0, 5)
	for i := range 5 {
		item := with(el(dom.Li, "", "item"), dom.NewText("x"))
		item.SetAttr("data-n", []string{"1", "2", "2", "3", "4"}[i])
		items = append(items, item)
	}
	items[3].AddClass("other")
	items[4].SetAttr("style", "--pad: 9px")
	list := with(el(dom.Ul, "list"), items...)
	root := page(list)
	sheets := []*Sheet{sheet(t, `
@function --double(--v) {
	result: calc(var(--v) * 2);
}

#list {
	--pad: 4px;
	--tone: #f00;
	--edge: 2px solid var(--tone);
}

.item {
	padding: var(--pad) var(--missing, 1px);
	margin: calc(var(--pad) + env(safe-area-inset-top, 0px));
	border: var(--edge);
	width: calc(attr(data-n type(<number>)) * var(--pad));
	height: calc(sibling-index() * var(--pad));
	min-width: --double(var(--pad));
	color: if(style(--tone: #f00): #0f0; else: var(--tone));
	outline: var(--pad) dotted var(--tone, blue);
}

.other {
	--pad: 6px;
}

#list.on .item {
	--tone: #00f;
}
`)}
	tr := browserTransitions()
	tr.Compute(root, sheets)
	sameAsFresh(t, root, sheets)

	list.AddClass("on")
	tr.Compute(root, sheets)

	sameAsFresh(t, root, sheets)
}

// Elements setting the same custom properties under one parent hold one
// map; each one whose value reads the element (attr()) and one of a
// registered property holds its own (that the map is found once is the
// engine's TestElementsSettingTheSameCustomPropertiesHoldOneMap on typed
// customs).
func TestElementsSettingTheSameCustomPropertiesHoldTheirMaps(t *testing.T) {
	item := func(classes ...string) *dom.Node {
		return with(el(dom.Li, "", append([]string{"item"}, classes...)...), dom.NewText("x"))
	}
	a, b, read, alsoRead, registered := item(), item(), item("read"), item("read"), item("sized")
	read.SetAttr("data-n", "7")
	alsoRead.SetAttr("data-n", "8")
	list := with(el(dom.Ul, "list"), a, b, read, alsoRead, registered)
	// A lang of their own keeps the items out of the style cache, so
	// each computes its custom properties.
	for _, n := range []*dom.Node{a, b, read, alsoRead, registered} {
		n.SetAttr("lang", "en")
	}
	cachedPage(t, `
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

	if styleOf(a).Customs.Identity() != styleOf(b).Customs.Identity() {
		t.Error("the two items alike hold two maps")
	}
	if styleOf(read).Customs.Identity() == styleOf(a).Customs.Identity() {
		t.Error("the item reading attr() shares a map")
	}
	if styleOf(read).Customs.Identity() == styleOf(alsoRead).Customs.Identity() {
		t.Error("two items reading attr() share a map")
	}
	if customTextOf(styleOf(alsoRead), "--n") != "8" {
		t.Errorf("the second reading item's --n is %q, want its own 8", customTextOf(styleOf(alsoRead), "--n"))
	}
	if styleOf(registered).Customs.Identity() == styleOf(a).Customs.Identity() {
		t.Error("the item of a registered property shares a map")
	}
	// An unregistered property keeps its calc() as written; a registered
	// one computes.
	if customTextOf(styleOf(a), "--step") != "calc(4px * 2)" || customTextOf(styleOf(read), "--n") != "7" ||
		customTextOf(styleOf(registered), "--size") != "32px" {
		t.Errorf("values: %q %q %q",
			customTextOf(styleOf(a), "--step"),
			customTextOf(styleOf(read), "--n"),
			customTextOf(styleOf(registered), "--size"))
	}
}
