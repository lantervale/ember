package svg_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// shapesSheets are read by a random page: the first always, the others come and go. The first
// reaches no shape by its element alone, so that an svg opens and closes with the classes round it.
//
//nolint:gochecknoglobals // a table, never written
var shapesSheets = []string{
	`.a rect { fill: red } .b > .c { opacity: .5 } .c + .e { stroke: blue } .e g:has(> .d) { fill: lime }
	 .a rect:first-child { stroke-width: 3px } .d { display: none } .e svg { color: teal } .e .b { fill: currentcolor }`,
	`rect:nth-child(2 of .c) { transform: translate(2px, 1px) } .a .b { fill: inherit; stroke: red }`,
	`* { visibility: visible } .c { visibility: hidden }`,
	`.e:not(.a) path { fill: var(--ink, gold) } .d { --ink: navy }`,
	`#group0 > .c { fill: tan } symbol .e, #symbol1 rect { fill: var(--dye, pink) } svg.a { --dye: plum }
	 .b use { --dye: olive } .c .e use { --dye: tan }`,
	`@keyframes come { from { opacity: 0 } to { opacity: .7; fill: olive } } .b { animation: come 1s forwards }
	 .a .c { animation: come 1s infinite reverse; transition: all 1s }`,
}

// TestShapesAfterChangesAreThoseOfAFreshPage changes a page of three svgs at random, and has each
// picture be that of a page built as the first one stands.
func TestShapesAfterChangesAreThoseOfAFreshPage(t *testing.T) {
	const seeds, steps = 60, 40
	for seed := range uint64(seeds) {
		random := rand.New(rand.NewPCG(seed, 1))
		page := newShapesPage()
		for step := range steps {
			did := page.change(random)
			require.Equal(t, page.copied().pictures(t), page.pictures(t), "seed %d, step %d: %s", seed, step, did)
		}
	}
}

// shapesPage is a page of svgs in a div each, and the sheets it has now.
type shapesPage struct {
	doc    *ui.Document
	body   *ui.Node
	svgs   []*ui.Node
	sheets []*ui.Sheet // in the order they came
}

func newShapesPage(opts ...ui.DocumentOption) *shapesPage {
	page := &shapesPage{doc: usual.Document(opts...)}
	page.sheets = append(page.sheets, css.AddSheet(page.doc, shapesSheets[0]))
	page.body = html.Div()
	page.doc.Body().Append(page.body)
	for range 3 {
		svg := ofSVG("svg", "viewBox", "0 0 8 8")
		group := ofSVG("g")
		group.Append(
			ofSVG("rect"),
			ofSVG("rect", "class", "first", "fill", "green"), // a class ahead, for attributes in one order
			ofSVG("path"),
		)
		id := fmt.Sprint("group", len(page.svgs))
		group.SetAttr("id", id)
		symbol := ofSVG("symbol", "id", fmt.Sprint("symbol", len(page.svgs)))
		symbol.Append(ofSVG("rect"), ofSVG("path"), ofSVG("use", "href", "#group0"))
		again := ofSVG("use", "href", "#symbol1", "id", fmt.Sprint("again", len(page.svgs)))
		svg.Append(group, ofSVG("rect"), symbol, again, ofSVG("use", "href", "#symbol1"), ofSVG("use", "href", "#"+id))
		page.svgs = append(page.svgs, svg)
		page.body.Append(html.Div(svg))
	}

	return page
}

// elements are those of the page that a change may be of, the shapes last.
func (p *shapesPage) elements() []*ui.Node {
	var all []*ui.Node
	var add func(n *ui.Node)
	add = func(n *ui.Node) {
		all = append(all, n)
		for _, c := range n.Children() {
			add(c)
		}
	}
	add(p.body)

	return all
}

func (p *shapesPage) change(random *rand.Rand) string {
	all := p.elements()
	n := all[random.IntN(len(all))]
	switch kind := random.IntN(8); kind {
	case 0:
		if at := 1 + random.IntN(len(shapesSheets)-1); at < len(p.sheets) {
			p.sheets[at].Remove()
			p.sheets = slices.Delete(p.sheets, at, at+1)

			return fmt.Sprintf("sheet %d out", at)
		}
		added := shapesSheets[1+random.IntN(len(shapesSheets)-1)]
		p.sheets = append(p.sheets, css.AddSheet(p.doc, added))

		return "in comes " + added
	case 1:
		if n.TagName() == "rect" || n.TagName() == "path" {
			n.Remove()

			return "a shape out"
		}
	case 2:
		if n.TagName() == "g" {
			n.Append(ofSVG("rect", "class", "c"))

			return "a shape in"
		}
	case 3:
		if n.TagName() == "use" {
			shown := fmt.Sprint([]string{"#group", "#symbol", "#again"}[random.IntN(3)], random.IntN(4))
			n.SetAttr("href", shown)

			return "a use shows " + shown
		}
	}

	class := string(rune('a' + random.IntN(5)))
	if n.HasClass(class) {
		n.RemoveClass(class)

		return n.TagName() + " loses " + class
	}
	n.AddClass(class)

	return n.TagName() + " gets " + class
}

// copied is a new page that stands as p does.
func (p *shapesPage) copied() *shapesPage {
	fresh := &shapesPage{doc: usual.Document()}
	for _, sheet := range p.sheets {
		css.AddSheet(fresh.doc, strings.Join(sheet.Rules(), "\n"))
	}
	var copyOf func(n *ui.Node) *ui.Node
	copyOf = func(n *ui.Node) *ui.Node {
		out := html.Div()
		if n.TagName() != "div" {
			out = ofSVG(n.TagName())
		}
		for _, name := range []string{"href", "id", "class", "fill", "viewBox"} {
			if value, has := n.Attr(name); has {
				out.SetAttr(name, value)
			}
		}
		for _, c := range n.Children() {
			out.Append(copyOf(c))
		}
		if n.TagName() == "svg" {
			fresh.svgs = append(fresh.svgs, out)
		}

		return out
	}
	fresh.body = copyOf(p.body)
	fresh.doc.Body().Append(fresh.body)

	return fresh
}

func (p *shapesPage) pictures(t *testing.T) []string {
	t.Helper()
	p.doc.Layout(geom.V2(300, 300))
	var drawn []string
	for _, svg := range p.svgs {
		drawn = append(drawn, drawnFrom(t, svg))
	}

	return drawn
}
