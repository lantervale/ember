package ui_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// pageSheet reads the top of a page in each way a style can.
const pageSheet = `
	:root { font-size: 10px; --gap: 6px; background: #eef; }
	:root.large { font-size: 16px; --gap: 12px; }
	:root.dark p { padding: 2px; }
	body { margin: 4px; }
	body.wide { margin: 20px; overflow: hidden; }
	p { margin: var(--gap) 0; width: 20rem; height: 2rem; }
	.half { width: 50%; height: 10vh; }
	html > body > p:first-child { height: 3rem; }
`

var pageSize = geom.V2(400, 300)

func documentNode(children ...*ui.Node) *ui.Node {
	page := dom.NewOfKind(dom.KindDocument, "", "")
	page.Append(children...)

	return page
}

func holding(n *ui.Node, children ...*ui.Node) *ui.Node {
	n.Append(children...)

	return n
}

func classed(tag, class string, children ...*ui.Node) *ui.Node {
	n := dom.NewElement(tag)
	if class != "" {
		n.SetAttr("class", class)
	}

	return holding(n, children...)
}

func pageDocument(page *ui.Node, options ...ui.DocumentOption) *ui.Document {
	options = append([]ui.DocumentOption{css.CSS(pageSheet), ui.Page(page)}, options...)

	return usual.Document(options...)
}

func paragraphs() []*ui.Node {
	return []*ui.Node{
		classed("p", "", dom.NewText("one")),
		classed("div", "half", dom.NewText("two")),
		classed("p", "", dom.NewText("three")),
	}
}

func TestAPageGivenShowsAsOneBuilt(t *testing.T) {
	built := usual.Document(css.CSS(pageSheet))
	built.HTML().AddClass("large")
	built.Body().AddClass("wide")
	built.Body().Append(paragraphs()...)
	built.Layout(pageSize)

	html := classed("html", "large", classed("body", "wide", paragraphs()...))
	page := documentNode(
		dom.NewOfKind(dom.KindDoctype, "html", ""),
		dom.NewOfKind(dom.KindComment, "", "a page"),
		html,
	)
	given := pageDocument(page)
	given.Layout(pageSize)

	assert.Same(t, html, given.HTML())
	assert.Same(t, page, html.Parent())
	requireShownAlike(t, built, given, "the page")
	assert.Nil(t, built.HTML().Parent(), "a page of the Document's own has no node above")
}

// requireShownAlike holds that two Documents show the same: each node its style and its box.
func requireShownAlike(t *testing.T, want, got *ui.Document, at string) {
	t.Helper()
	wanted, shown := pageNodes(want), pageNodes(got)
	require.Len(t, shown, len(wanted), at)

	for i, n := range shown {
		where := fmt.Sprintf("%s, node %d, a %s", at, i, n.TagName())
		require.Equal(t, want.BorderBox(wanted[i]), got.BorderBox(n), where)
		if !n.IsText() {
			require.Equal(t, css.ComputedStyle(want, wanted[i]), css.ComputedStyle(got, n), where)
		}
	}
}

func pageNodes(d *ui.Document) []*ui.Node {
	nodes := []*ui.Node{d.HTML()}
	for n := range d.HTML().Descendants() {
		nodes = append(nodes, n)
	}

	return nodes
}

func copiedPage(n *ui.Node) *ui.Node {
	switch dom.KindOf(n) { //nolint:exhaustive // the pages here hold no other
	case dom.KindText:
		return dom.NewText(n.Text())
	case dom.KindDocument:
		same := documentNode()
		for c := range n.Descendants() {
			if c.Parent() == n {
				same.Append(copiedPage(c))
			}
		}

		return same
	}

	same := dom.NewElementNS(dom.NamespaceOf(n), n.TagName())
	for a := range dom.AttributesOf(n) {
		same.SetAttr(a.Name, a.Value)
	}
	for _, c := range n.Children() {
		same.Append(copiedPage(c))
	}

	return same
}

// TestAPageWhoseTopIsReplacedShowsAsOneMadeSo changes the html and the body of a page by
// chance, and holds it against the same page given to a new Document at each step.
func TestAPageWhoseTopIsReplacedShowsAsOneMadeSo(t *testing.T) {
	for seed := range uint64(12) {
		by := rand.New(rand.NewPCG(seed, 9))
		page := documentNode(classed("html", "", classed("body", "", paragraphs()...)))
		d := pageDocument(page)
		d.Layout(pageSize)

		for step := range 25 {
			change := changeTop(page, by)
			d.Layout(pageSize)

			fresh := pageDocument(copiedPage(page))
			fresh.Layout(pageSize)
			requireShownAlike(t, fresh, d, fmt.Sprintf("seed %d, step %d, %s", seed, step, change))
		}
	}
}

func changeTop(page *ui.Node, by *rand.Rand) string {
	top := dom.FirstChild(page)
	if top == nil {
		page.Append(classed("html", "", classed("body", "", paragraphs()...)))

		return "an html where there was none"
	}

	class := []string{"", "large", "dark", "large dark"}[by.IntN(4)]
	switch by.IntN(7) {
	case 0:
		another := classed("html", class, top.Children()...)
		top.Remove()
		page.Append(another)

		return "another html with the old body"
	case 1:
		top.Remove()
		page.Append(classed("html", class, classed("body", "wide", paragraphs()...)))

		return "another html and another body"
	case 2:
		for _, body := range top.Children() {
			body.Remove()
		}
		top.Append(classed("body", []string{"", "wide"}[by.IntN(2)], paragraphs()...))

		return "another body"
	case 3:
		for _, body := range top.Children() {
			body.Remove()
		}

		return "no body"
	case 4:
		top.Remove()

		return "no html"
	case 5:
		top.Remove()
		page.Append(classed("feed", "", classed("body", "wide", paragraphs()...)))

		return "a top that is no html"
	}
	top.SetAttr("class", class)

	return "a class of the html"
}

// TestAnAnimationStartsAgainUnderAnotherHTML holds a body taken out with its html, and put in
// another, against a page made so at that moment: what ran in it has started anew.
// The steps keep the last digits of two clocks out of it.
func TestAnAnimationStartsAgainUnderAnotherHTML(t *testing.T) {
	moving := css.CSS(`@keyframes fade { from { opacity: 0 } to { opacity: 1 } } p { animation: fade 10s steps(100) }`)
	page := documentNode(classed("html", "", classed("body", "", paragraphs()...)))
	d := pageDocument(page, moving)
	run := running(d)
	run(120)

	top := dom.FirstChild(page)
	body := top.Children()[0]
	top.Remove()
	page.Append(classed("html", "large", body))
	run(30)

	fresh := pageDocument(copiedPage(page), moving)
	running(fresh)(30)
	requireShownAlike(t, fresh, d, "half a second after")
}

// running shows d in a window, and gives what runs frames of it.
func running(d *ui.Document) func(frames int) {
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)
	w := ember.New().AddEntities(win)

	return func(frames int) { w.RunFrames(frames) }
}

// TestTheHeadOfAPageGivenIsNotShown holds that what a page keeps in its head is in the tree,
// where selectors count it, and is neither laid out nor fetched.
func TestTheHeadOfAPageGivenIsNotShown(t *testing.T) {
	link := classed("link", "")
	link.SetAttr("rel", "icon")
	link.SetAttr("href", "icon.png")
	head := classed("head", "",
		classed("title", "", dom.NewText("a title")),
		classed("meta", ""),
		link,
		classed("base", ""),
		classed("style", "", dom.NewText("p { color: red }")),
		classed("script", "", dom.NewText("run()")),
		classed("template", ""),
	)
	body := classed("body", "", paragraphs()...)
	d := pageDocument(
		documentNode(classed("html", "", head, body)),
		css.CSS("head + body { padding: 3px }"),
		ui.FetchImages(func(url string, _ ui.RequestModifiers) ([]byte, error) {
			t.Errorf("%s is fetched", url)

			return nil, errors.New("no picture")
		}),
	)

	d.Layout(pageSize)

	assert.Empty(t, d.BorderBox(head))
	for n := range head.Descendants() {
		assert.Empty(t, d.BorderBox(n), n.TagName())
	}
	assert.InDelta(t, 4, d.BorderBox(body).Y, 0.01, "the margin of the body alone is above it")
	assert.InDelta(t, 4+3+6, d.BorderBox(body.Children()[0]).Y, 0.01, "a selector finds the head beside it")
}

func TestAPageWithoutItsHTMLOrItsBodyHasEmptyOnesOfNoPage(t *testing.T) {
	page := documentNode()
	d := pageDocument(page)
	d.Layout(pageSize)

	html, body := d.HTML(), d.Body()
	assert.Equal(t, "html", html.TagName())
	assert.Equal(t, "body", body.TagName())
	assert.Nil(t, html.Parent())
	assert.Nil(t, body.Parent())
	assert.Same(t, html, d.HTML())
	assert.Same(t, body, d.Body())

	own := classed("html", "")
	page.Append(own)
	assert.Same(t, own, d.HTML(), "at once, with no frame between")
	assert.Same(t, body, d.Body())

	first, second := classed("body", ""), classed("body", "")
	own.Append(first, second)
	assert.Same(t, first, d.Body())
	first.Remove()
	assert.Same(t, second, d.Body())
	own.Remove()
	assert.Same(t, html, d.HTML())
	assert.Same(t, body, d.Body(), "the same as before")
}

func TestAPageKeepsItsLanguageAndItsScrollUnderAnotherHTML(t *testing.T) {
	tall := func() *ui.Node {
		block := classed("div", "")
		block.SetAttr("style", "height: 2000px")

		return classed("html", "", classed("body", "", block))
	}
	page := documentNode(tall())
	d := pageDocument(page, ui.ScrollingViewport(), ui.Language("fr"))
	d.Layout(pageSize)
	d.SetScroll(d.HTML(), geom.V2(0, 300))
	d.Layout(pageSize)

	dom.FirstChild(page).Remove()
	page.Append(tall())
	d.Layout(pageSize)

	assert.Equal(t, geom.V2(0, 300), d.Scroll(d.HTML()))
	assert.Equal(t, "fr", d.Language())
	assert.Contains(t, d.Scrolled(), d.HTML())

	dom.FirstChild(page).Remove()
	page.Append(classed("html", "", classed("body", "", paragraphs()...)))
	d.Layout(pageSize)
	assert.Zero(t, d.Scroll(d.HTML()).Y, "a page too short to scroll")
}

// pressing shows d in a window, and gives what presses a key there while nothing has the focus.
func pressing(d *ui.Document) func() {
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return func() {
		win.Input().SetKey(input.KeyA, true)
		w.RunFrames(1)
		win.Input().SetKey(input.KeyA, false)
		w.RunFrames(2)
	}
}

func TestAnEventGoesUpToTheDocumentNodeOfAPageGiven(t *testing.T) {
	var heard []string
	page := documentNode(classed("html", "", classed("body", "", paragraphs()...)))
	ui.OnKey(func(e ui.Event) { heard = append(heard, e.Node.TagName()) }).Apply(page)
	press := pressing(pageDocument(page, ui.KeysFirst()))

	press()
	dom.FirstChild(page).Children()[0].Remove()
	press()
	dom.FirstChild(page).Remove()
	press()

	assert.Equal(t, []string{"body", "html", "#document"}, heard)
}

func TestADocumentWritesNothingInAPageGiven(t *testing.T) {
	html := classed("html", "", classed("body", "", paragraphs()...))
	d := pageDocument(documentNode(html))
	press := pressing(d)
	press()

	for a := range dom.AttributesOf(html) {
		t.Errorf("the html has %s=%q", a.Name, a.Value)
	}
	for a := range dom.AttributesOf(d.Body()) {
		t.Errorf("the body has %s=%q", a.Name, a.Value)
	}
}

func TestAPageIsADocumentNodeThatNoOtherDocumentShows(t *testing.T) {
	assert.PanicsWithValue(t, "ui: Page takes a document node, not a div", func() {
		pageDocument(dom.NewElement("div"))
	})

	page := documentNode()
	pageDocument(page)
	assert.PanicsWithValue(t, "ui: Page: a Document shows this page already", func() {
		pageDocument(page)
	})
}
