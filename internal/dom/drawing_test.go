package dom_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

const (
	htmlSpace  = "http://www.w3.org/1999/xhtml"
	svgSpace   = "http://www.w3.org/2000/svg"
	xlinkSpace = "http://www.w3.org/1999/xlink"
)

// shape is an element of SVG with attributes given by name then value.
func shape(name string, attributes ...string) *dom.Node {
	n := dom.NewElementNS(svgSpace, name)
	for i := 0; i < len(attributes); i += 2 {
		n.SetAttr(attributes[i], attributes[i+1])
	}

	return n
}

func holding(n *dom.Node, children ...*dom.Node) *dom.Node {
	n.Append(children...)

	return n
}

// drawnFrom is what the picture of an svg has between its own tags.
func drawnFrom(t *testing.T, svg *dom.Node) string {
	t.Helper()
	address, ok := dom.Picture(svg)
	require.True(t, ok)
	text, err := url.PathUnescape(address)
	require.NoError(t, err)
	_, inside, opened := strings.Cut(text, ">")
	require.True(t, opened)

	return strings.TrimSuffix(inside, "</svg>")
}

func TestAnSvgIsDrawnFromWhatItHolds(t *testing.T) {
	style := holding(shape("style"), dom.NewText(".a > .b { fill: red }"))
	gradient := shape("linearGradient", "id", "sky", "gradientUnits", "userSpaceOnUse")
	use := shape("use")
	dom.SetAttrNS(use, xlinkSpace, "xlink:href", "#sky")
	label := holding(shape("text", "x", `"1"`), dom.NewText("a & b"), dom.NewOfKind(dom.KindCDATA, "", "<c>"))
	foreign := holding(shape("foreignObject"), dom.NewElementNS(htmlSpace, "p"))
	odd := shape("path", "@click", "run()", "d", "M0 0", "xmlns:x", "urn:x", "title", "a\x01b")
	svg := holding(shape("svg"), style, gradient, use, label, foreign, odd, shape("a<b"))
	svg.Append(dom.NewOfKind(dom.KindComment, "", "no part of it"))

	want := `<style>.a &gt; .b { fill: red }</style>` +
		`<linearGradient id="sky" gradientUnits="userSpaceOnUse"></linearGradient>` +
		`<use xlink:href="#sky"></use>` +
		`<text x="&#34;1&#34;">a &amp; b&lt;c&gt;</text>` +
		`<foreignObject><p xmlns="http://www.w3.org/1999/xhtml"></p></foreignObject>` +
		`<path d="M0 0" title="ab"></path>`
	assert.Equal(t, want, dom.MarkupOf(svg))
	assert.Equal(t, want, drawnFrom(t, svg))
}

func TestAnSvgThatHoldsNothingIsDrawnFromItsMarkup(t *testing.T) {
	svg := dom.NewElement(dom.Svg)
	dom.SetMarkup(svg, "<path/>")
	assert.Equal(t, "<path/>", drawnFrom(t, svg))

	circle := shape("circle")
	svg.Append(circle)
	assert.Equal(t, "<circle></circle>", drawnFrom(t, svg))

	circle.Remove()
	assert.Equal(t, "<path/>", drawnFrom(t, svg))
}

func TestAChangeInAnSvgHasItDrawnAgain(t *testing.T) {
	type picture struct{ svg, group, path, word *dom.Node }

	for name, change := range map[string]func(p picture){
		"an attribute":   func(p picture) { p.path.SetAttr("d", "M1 1") },
		"a class":        func(p picture) { p.path.AddClass("on") },
		"a text":         func(p picture) { p.word.SetText("two") },
		"a child more":   func(p picture) { p.group.Append(shape("rect")) },
		"a child less":   func(p picture) { p.path.Remove() },
		"one of its own": func(p picture) { p.svg.Append(shape("line")) },
	} {
		p := picture{word: dom.NewText("one"), path: shape("path", "d", "M0 0")}
		p.group = holding(shape("g"), p.path, holding(shape("text"), p.word))
		p.svg = holding(shape("svg"), p.group)
		page := holding(dom.NewElement(dom.Div), p.svg)
		before := drawnFrom(t, p.svg)
		for _, n := range []*dom.Node{page, p.svg} {
			dom.Data(n).Dirty = 0
		}

		change(p)

		assert.NotEqual(t, before, drawnFrom(t, p.svg), name)
		assert.NotZero(t, dom.Data(p.svg).Dirty&dom.DirtyLayout, name)
		assert.NotZero(t, dom.Data(page).Dirty&dom.DirtyDescendant, name)
	}
}

// icons is a page with a sheet of symbols and an icon that uses one of them.
type icons struct {
	page, sheet, symbol, icon *dom.Node
}

func newIcons() icons {
	p := icons{
		page:   dom.NewElement(dom.HTML),
		symbol: holding(shape("symbol", "id", "bell"), shape("path", "fill", "url(#gold)")),
	}
	gold := shape("linearGradient", "id", "gold", "href", "#metal")
	metal := shape("linearGradient", "id", "metal", "href", "#gold")
	p.sheet = holding(shape("svg"), p.symbol, holding(shape("defs"), gold, metal))
	p.icon = holding(shape("svg"), shape("use", "href", "#bell"))
	p.page.Append(p.sheet, holding(dom.NewElement(dom.Div), p.icon))

	return p
}

// again follows what the icon borrows as a frame does, and reports whether it is to be drawn
// again.
func (p icons) again(t *testing.T) bool {
	t.Helper()
	dom.Data(p.icon).Dirty = 0
	dom.FollowLent(p.page)

	return dom.Data(p.icon).Dirty&dom.DirtyLayout != 0
}

func TestAnSvgBorrowsWhatItRefersToElsewhereInThePage(t *testing.T) {
	p := newIcons()

	drawn := drawnFrom(t, p.icon)

	assert.Equal(t, `<defs><symbol id="bell"><path fill="url(#gold)"></path></symbol>`+
		`<linearGradient id="gold" href="#metal"></linearGradient>`+
		`<linearGradient id="metal" href="#gold"></linearGradient></defs>`+
		`<use href="#bell"></use>`, drawn, "with what that refers to, each once")
	assert.False(t, p.again(t), "nothing changed")
}

func TestAnSvgIsDrawnAgainWhenWhatItBorrowedChanges(t *testing.T) {
	for name, test := range map[string]struct {
		change func(p icons)
		want   string
	}{
		"the symbol's shape": {
			func(p icons) { dom.FirstChild(p.symbol).SetAttr("d", "M9 9") },
			"M9 9",
		},
		"the symbol goes": {
			func(p icons) { p.symbol.Remove() },
			`<use href="#bell"></use>`,
		},
		"another takes its id": {
			func(p icons) {
				p.page.InsertBefore(holding(shape("svg"), shape("symbol", "id", "bell", "class", "new")), p.sheet)
			},
			`class="new"`,
		},
		"the symbol's id": {
			func(p icons) { p.symbol.SetAttr("id", "horn") },
			`<use href="#bell"></use>`,
		},
	} {
		p := newIcons()
		before := drawnFrom(t, p.icon)

		test.change(p)

		assert.True(t, p.again(t), name)
		after := drawnFrom(t, p.icon)
		assert.NotEqual(t, before, after, name)
		assert.Contains(t, after, test.want, name)
		assert.False(t, p.again(t), "%s, once drawn", name)
	}
}

// A hidden icon is not drawn, and asks for no layout at each change of its symbol.
func TestAnSvgThatIsNotDrawnIsToldOnceThatItsSymbolChanged(t *testing.T) {
	p := newIcons()
	drawnFrom(t, p.icon)
	path := dom.FirstChild(p.symbol)

	path.SetAttr("d", "M1 1")
	assert.True(t, p.again(t))

	path.SetAttr("d", "M2 2")
	assert.False(t, p.again(t))
	assert.Contains(t, drawnFrom(t, p.icon), "M2 2", "what it is now, once it is drawn")

	path.SetAttr("d", "M3 3")
	assert.True(t, p.again(t))
}

func TestAnSvgIsDrawnAgainOnceWhatItRefersToComes(t *testing.T) {
	icon := holding(shape("svg"), shape("use", "href", "#bell"))
	page := holding(dom.NewElement(dom.HTML), icon)
	require.Equal(t, `<use href="#bell"></use>`, drawnFrom(t, icon))

	page.Append(holding(shape("svg"), shape("symbol", "id", "bell")))
	p := icons{page: page, icon: icon}

	assert.True(t, p.again(t))
	assert.Equal(t, `<defs><symbol id="bell"></symbol></defs><use href="#bell"></use>`, drawnFrom(t, icon))
}

func TestWhatAnSvgDoesNotBorrow(t *testing.T) {
	for name, build := range map[string]func(page, icon *dom.Node){
		"an element of HTML": func(page, icon *dom.Node) {
			other := dom.NewElement(dom.Div)
			other.SetAttr("id", "a")
			page.Append(other)
			icon.Append(shape("use", "href", "#a"))
		},
		"what it holds itself": func(_, icon *dom.Node) {
			icon.Append(shape("symbol", "id", "a"), shape("use", "href", "#a"))
		},
		"where a link leads": func(page, icon *dom.Node) {
			page.Append(holding(shape("svg"), shape("symbol", "id", "a")))
			icon.Append(shape("a", "href", "#a"))
		},
		"a picture by its address": func(page, icon *dom.Node) {
			page.Append(holding(shape("svg"), shape("symbol", "id", "a")))
			icon.Append(shape("image", "href", "sheet.svg#a"))
		},
	} {
		page, icon := dom.NewElement(dom.HTML), shape("svg")
		page.Append(icon)
		build(page, icon)

		assert.NotContains(t, drawnFrom(t, icon), "<defs>", name)
	}
}

// The page's first element of an id is the one meant, as in a browser, though the svg holds
// another.
func TestOfTwoElementsOfAnIDThePagesFirstIsTaken(t *testing.T) {
	first := holding(shape("svg"), shape("linearGradient", "id", "a", "class", "first"))
	icon := holding(shape("svg"), shape("linearGradient", "id", "a"), shape("path", "fill", `url("#a")`))
	holding(dom.NewElement(dom.HTML), first, icon)

	drawn := drawnFrom(t, icon)

	assert.True(t, strings.HasPrefix(drawn, `<defs><linearGradient id="a" class="first">`), drawn)
}

// An icon goes to another page, whose symbols it follows from then on, and back.
func TestAnSvgThatBorrowsMovesToAnotherPage(t *testing.T) {
	one, two := newIcons(), newIcons()
	two.symbol.AddClass("other")
	require.NotContains(t, drawnFrom(t, one.icon), "other")

	for _, there := range []struct {
		page, home icons
		want       string
	}{
		{two, one, `class="other"`},
		{one, two, `id="bell"`},
	} {
		there.page.page.Append(one.icon)
		dom.FollowLent(there.page.page)
		assert.Contains(t, drawnFrom(t, one.icon), there.want)
		dom.FollowLent(there.home.page)

		moved := icons{page: there.page.page, icon: one.icon}
		require.False(t, moved.again(t))
		dom.FirstChild(there.page.symbol).SetAttr("d", "M7 7"+there.want[:2])
		assert.True(t, moved.again(t), "it follows the page it is in")
		assert.Contains(t, drawnFrom(t, one.icon), "M7 7")
	}
}

// What holds an icon goes to another page, as a body put in a new html, and the old page is
// followed no more: the icon, not touched itself, takes the new page's symbols and follows them.
func TestAnSvgFollowsThePageThatWhatHoldsItMovedTo(t *testing.T) {
	old, page := newIcons(), newIcons()
	page.symbol.AddClass("other")
	require.NotContains(t, drawnFrom(t, old.icon), "other")

	page.page.Append(old.icon.Parent())

	assert.Contains(t, drawnFrom(t, old.icon), `class="other"`)
	moved := icons{page: page.page, icon: old.icon}
	require.False(t, moved.again(t))
	dom.FirstChild(page.symbol).SetAttr("d", "M7 7")
	assert.True(t, moved.again(t))
	assert.Contains(t, drawnFrom(t, old.icon), "M7 7")
}
