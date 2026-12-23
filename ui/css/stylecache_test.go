package css //nolint:testpackage // swaps cacheOff and reads the cache

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// The cache computes the styles computing each element does (decision
// 0285): on a page of every kind of rule, styled once, then again after
// a class moved on the root and on an element inside.
func TestTheCacheComputesTheSameStyles(t *testing.T) {
	twoWays(t, &cacheOff, "the cache off and on", func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
		page, sheet := article(6)
		root, _ := pageOf(t, page)
		s, warns := Parse("article.css", sheet+`
.night p { color: #ddd; background: #222; }
.night a { color: #9cf; }
li.mark { font-weight: bold; }
`)
		if len(warns) > 0 {
			t.Fatal(warnings(warns))
		}
		run := func(tr *Transitions) {
			root.AddClass("night")
			tr.Compute(root, []*Sheet{s})
			if items := withTag(root, dom.Li); len(items) > 0 {
				items[0].AddClass("mark")
			}
		}
		return root, []*Sheet{s}, run
	})
}

// So does a page whose elements, cached alike, start transitions: the
// cached style is the one they run to.
func TestATransitionStartsFromACachedStyle(t *testing.T) {
	twoWays(t, &cacheOff, "the cache off and on", func(t *testing.T) (*dom.Node, []*Sheet, func(*Transitions)) {
		list := with(el(dom.Ul, "list"),
			with(el(dom.Li, "", "c"), dom.NewText("one")),
			with(el(dom.Li, "", "c"), dom.NewText("two")),
			with(el(dom.Li, "", "c"), dom.NewText("three")))
		root := page(list)
		sheets := []*Sheet{sheet(t, `
.c {
	color: #000;
	width: 10px;
	transition: color 1s linear, width 1s linear;
}

.list.on .c {
	color: #fff;
	width: 50px;
}
`)}
		run := func(tr *Transitions) {
			list.AddClass("on")
			tr.Compute(root, sheets)
			tr.Step(0.5)
		}
		return root, sheets, run
	})
}

// withClass are root's elements of the class, in tree order, and withTag
// those of the tag.
func withClass(root *dom.Node, class string) []*dom.Node {
	return elementsWhere(root, func(n *dom.Node) bool { return n.HasClass(class) })
}

func withTag(root *dom.Node, tag dom.Tag) []*dom.Node {
	return elementsWhere(root, func(n *dom.Node) bool { return n.Tag() == tag })
}

func elementsWhere(root *dom.Node, is func(*dom.Node) bool) []*dom.Node {
	var out []*dom.Node
	root.Walk(func(n *dom.Node) bool {
		if !n.IsText() && is(n) {
			out = append(out, n)
		}
		return true
	})

	return out
}

func cachedPage(t *testing.T, css string, kids ...*dom.Node) (*dom.Node, *Transitions) {
	t.Helper()
	root := page(kids...)
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, []*Sheet{sheet(t, css)})

	return root, tr
}

// Elements matched by the same declarations under one parent hold one
// style, and so do their children, matched alike.
func TestElementsMatchedAlikeUnderOneParentHoldOneStyle(t *testing.T) {
	item := func() *dom.Node {
		return with(el(dom.Li, "", "item"), with(el(dom.Span, "", "name"), dom.NewText("x")))
	}
	first := with(el(dom.Ul, "", "list"), item(), item(), item())
	second := with(el(dom.Ul, "", "list"), item(), item())
	root, tr := cachedPage(t, `
.list {
	padding: 4px;
}

.item {
	margin: 2px;
}

.name {
	color: #f00;
}
`, first, second)

	if styleOf(first) != styleOf(second) {
		t.Error("the two lists hold two styles")
	}
	items := withClass(root, "item")
	for _, li := range items[1:] {
		if styleOf(li) != styleOf(items[0]) {
			t.Errorf("%s holds a style of its own", describe(li))
		}
	}
	names := withClass(root, "name")
	for _, span := range names[1:] {
		if styleOf(span) != styleOf(names[0]) {
			t.Errorf("%s holds a style of its own", describe(span))
		}
	}
	// The second list, four items and four names.
	if got := tr.Cached(); got != 9 {
		t.Errorf("%d answered from the cache, want 9", got)
	}
	if styleOf(names[0]).Color != hex("#f00") || styleOf(items[0]).Margin.Top != computed.Px(2) {
		t.Error("the shared styles are not the elements' own")
	}
}

// An element whose style reads the element itself is computed for itself:
// an inline style, a lang, attr(), a presentational attribute.
func TestAnElementReadForItselfIsNotCached(t *testing.T) {
	plain := with(el(dom.Li, "", "item"), dom.NewText("plain"))
	inline := with(el(dom.Li, "", "item"), dom.NewText("inline"))
	inline.SetAttr("style", "color: #0f0")
	german := with(el(dom.Li, "", "item"), dom.NewText("deutsch"))
	german.SetAttr("lang", "de")
	narrow := with(el(dom.Li, "", "item", "padded"), dom.NewText("narrow"))
	narrow.SetAttr("data-pad", "3")
	wide := with(el(dom.Li, "", "item", "padded"), dom.NewText("wide"))
	wide.SetAttr("data-pad", "30")
	list := with(el(dom.Ul, "", "list"), plain, inline, german, narrow, wide)
	_, tr := cachedPage(t, `
.item {
	margin: 2px;
}

.padded {
	padding-left: attr(data-pad px);
}
`, list)

	if styleOf(inline) == styleOf(plain) || styleOf(inline).Color != hex("#0f0") {
		t.Error("the inline style is lost")
	}
	if styleOf(german) == styleOf(plain) || styleOf(german).Font.Lang != "de" {
		t.Error("the lang is lost")
	}
	if styleOf(narrow) == styleOf(wide) || styleOf(narrow).Padding.Left != computed.Px(3) ||
		styleOf(wide).Padding.Left != computed.Px(30) {
		t.Errorf("attr() paddings %v and %v", styleOf(narrow).Padding.Left, styleOf(wide).Padding.Left)
	}
	if got := tr.Cached(); got != 0 {
		t.Errorf("%d answered from the cache, want none", got)
	}
}

// The cache empties with the sheets: a restyle under new ones holds
// only entries it computed.
func TestTheCacheEmptiesWithTheSheets(t *testing.T) {
	item := func() *dom.Node { return with(el(dom.Li, "", "item"), dom.NewText("x")) }
	list := with(el(dom.Ul, "", "list"), item(), item(), item())
	root, tr := cachedPage(t, `.item { margin: 2px; }`, list)
	if tr.cache.count == 0 {
		t.Fatal("nothing cached")
	}
	before := tr.cache.gen

	tr.Compute(root, []*Sheet{sheet(t, `.item { margin: 5px; }`)})

	for _, list := range tr.cache.entries {
		for _, e := range list {
			if e.gen <= before {
				t.Fatal("an entry of the old sheets stays")
			}
		}
	}
	if styleOf(list.Children()[2]).Margin.Top != computed.Px(5) {
		t.Error("the new sheet's margin is lost")
	}
}

// Over its cap, the cache lets go of the entries a restyle did not use.
func TestTheCacheLetsGoOfTheEntriesARestyleDidNotUse(t *testing.T) {
	c := &styleCache{}
	parent := computed.Blank()
	casc := cascaded{longhands: make([]*Declaration, len(longhands))}
	c.open(nil, false)
	for i := range cacheCap + 1 {
		custom := rules.NewDeclaration(rules.Parts{Name: "--v", Important: i%2 == 0})
		casc.custom = []*Declaration{&custom}
		c.store(c.keyOf(parent, dom.Tag(i%200), casc), casc, computed.Blank())
	}
	c.open(nil, false)
	kept := c.find(c.keyOf(parent, dom.Tag(cacheCap%200), casc), casc)
	if kept == nil {
		t.Fatal("the last entry stored is not found")
	}

	c.sweep()

	if c.count != 1 || c.find(c.keyOf(parent, dom.Tag(cacheCap%200), casc), casc) != kept {
		t.Errorf("%d entries kept, want the one used", c.count)
	}
}

// Elements alike whose declarations come from a style attribute or
// presentational attributes hold one style too: each text is parsed
// once, each value of a hint declared once, and the declarations stand
// for every element carrying it.
func TestElementsWithTheSameAttributesHoldOneStyle(t *testing.T) {
	icon := func() *dom.Node {
		img := el(dom.Img, "")
		img.SetAttr("width", "16")
		img.SetAttr("height", "16")
		img.SetAttr("style", "vertical-align: middle")
		return img
	}
	a, b := icon(), icon()
	root, tr := cachedPage(t, `img { margin: 1px; }`, with(el(dom.P, ""), a, b))
	_ = root

	if styleOf(a) != styleOf(b) {
		t.Error("the two icons hold two styles")
	}
	if styleOf(a).Size.Width != computed.Px(16) || styleOf(a).VerticalAlign != computed.AlignMiddle {
		t.Errorf("the attributes are lost: width %v, vertical-align %v", styleOf(a).Size.Width, styleOf(a).VerticalAlign)
	}
	if got := len(tr.inlines.parsed); got != 1 {
		t.Errorf("%d texts parsed, want the style attribute's alone", got)
	}
	if tr.Cached() != 1 {
		t.Errorf("%d answered from the cache, want 1", tr.Cached())
	}
}

// Elements alike that change together each transition from their own
// style: the first one's style, holding its transition's value, is no
// answer for the next, which would transition to that value instead of
// the declarations'.
func TestElementsAlikeEachTransitionFromTheirOwnStyle(t *testing.T) {
	divs := []*dom.Node{el(dom.Div, ""), el(dom.Div, ""), el(dom.Div, "")}
	root := page(divs...)
	sheets := []*Sheet{sheet(t, `div { font-size: 10px; min-width: 1em; transition: font-size steps(2, start) 10s; }
		.change { font-size: 20px; }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	for i, d := range divs {
		d.AddClass("change")
		tr.Compute(root, sheets)
		shown := dom.Data(d).Shown
		if shown == nil {
			shown = dom.Data(d).Style
		}
		assert.InDelta(t, 15, shown.Font.Size, 1e-3, "div %d: half way from 10 to 20 at the start of its steps", i)
		assert.InDelta(t, 15, shown.MinSize.Width.Px, 1e-3, "div %d: 1em of the transitioning font size", i)
	}
}

// The ::before and ::after of elements alike hold one style each, as the
// elements do: their declarations under the element's style decide it.
// One whose content reads the element (attr()) holds its own.
func TestPseudoElementsOfElementsAlikeHoldOneStyle(t *testing.T) {
	item := func(classes ...string) *dom.Node {
		return with(el(dom.Li, "", append([]string{"item"}, classes...)...), dom.NewText("x"))
	}
	a, b, c, read := item(), item(), item(), item("read")
	read.SetAttr("data-mark", "!")
	root, tr := cachedPage(t, `
.item::before {
	content: "- ";
	color: #f00;
}

.item {
	counter-increment: n;
}

.item::after {
	content: counter(n);
}

.read::before {
	content: attr(data-mark);
}
`, with(el(dom.Ul, "", "list"), a, b, c, read))
	_ = root

	before := func(n *dom.Node) *computed.Computed { return styleOf(dom.Data(n).Before) }
	after := func(n *dom.Node) *computed.Computed { return styleOf(dom.Data(n).After) }
	for _, n := range []*dom.Node{b, c} {
		if before(n) != before(a) || after(n) != after(a) {
			t.Errorf("%s: its pseudo-elements hold styles of their own", describe(n))
		}
	}
	if before(read) == before(a) {
		t.Error("the ::before reading attr() shares a style")
	}
	if after(read) != after(a) {
		t.Error("the ::after of the reading item, alike, holds its own style")
	}
	if before(a).Color != hex("#f00") || dom.Data(c).After.Children()[0].Text() != "3" {
		t.Errorf("the pseudo-elements are wrong: color %v, third counter %q", before(a).Color,
			dom.Data(c).After.Children()[0].Text())
	}
	// b, c and read hold a's style (a data attribute is no hint), then
	// the ::before of b and c and the ::after of b, c and read.
	if tr.Cached() != 3+2+3 {
		t.Errorf("%d answered from the cache, want 8", tr.Cached())
	}
}

// A restyle leaving an element's style equal keeps its pseudo-elements'
// nodes and styles, the cache holding them: nothing of the cache is
// recycled.
func TestARestyleKeepsThePseudoElementsOfUnchangedElements(t *testing.T) {
	a, b := with(el(dom.Li, "", "item"), dom.NewText("x")), with(el(dom.Li, "", "item"), dom.NewText("x"))
	list := with(el(dom.Ul, "", "list"), a, b)
	root, tr := cachedPage(t, `
.item::before {
	content: "- ";
	color: #f00;
}

.on .item {
	margin: 1px;
}
`, list)
	sheets := []*Sheet{sheet(t, `
.item::before {
	content: "- ";
	color: #f00;
}

.on .item {
	margin: 1px;
}
`)}
	beforeA, beforeB := dom.Data(a).Before, dom.Data(b).Before
	list.AddClass("on")
	tr.Compute(root, sheets)
	list.AddClass("on")
	tr.Compute(root, sheets)

	if dom.Data(a).Before != beforeA || dom.Data(b).Before != beforeB {
		t.Error("the ::before nodes were remade")
	}
	if styleOf(beforeA).Color != hex("#f00") || styleOf(beforeB) != styleOf(beforeA) {
		t.Errorf("the ::before styles: %v and shared %v", styleOf(beforeA).Color, styleOf(beforeB) == styleOf(beforeA))
	}
}

// A ::selection or ::-webkit-scrollbar rule keeps out of the cache the
// elements it matches, not every element its bucket may name: one such
// rule with a universal subject under a class leaves the rest of the
// page sharing.
func TestASelectionRuleKeepsOutOnlyTheElementsItMatches(t *testing.T) {
	item := func() *dom.Node { return with(el(dom.Li, "", "item"), dom.NewText("x")) }
	plain := with(el(dom.Ul, "", "list"), item(), item(), item())
	code := with(el(dom.Ul, "", "list", "code"), item(), item())
	scroller := with(el(dom.Ul, "", "list", "scroller"), item(), item())
	root, tr := cachedPage(t, `
.item {
	margin: 1px;
}

.code ::selection {
	background-color: #f00;
}

.scroller ::-webkit-scrollbar {
	width: 4px;
}
`, plain, code, scroller)
	_ = root

	items := withClass(plain, "item")
	for _, li := range items[1:] {
		if styleOf(li) != styleOf(items[0]) {
			t.Errorf("%s under no such rule holds a style of its own", describe(li))
		}
	}
	coded := withClass(code, "item")
	if styleOf(coded[0]) == styleOf(coded[1]) || !styleOf(coded[0]).HasSelection {
		t.Errorf("the items the ::selection rule matches: shared %v, selection %v",
			styleOf(coded[0]) == styleOf(coded[1]), styleOf(coded[0]).HasSelection)
	}
	scrolled := withClass(scroller, "item")
	if styleOf(scrolled[0]) == styleOf(scrolled[1]) {
		t.Error("the items the scrollbar rule matches share a style")
	}
	// the two plain items after the first, and the three lists' second
	// and third list hold the first's style: the lists differ by class
	// but not by declarations.
	if tr.Cached() < 2 {
		t.Errorf("%d answered from the cache, want the plain items at least", tr.Cached())
	}
}
