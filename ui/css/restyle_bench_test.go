package css //nolint:testpackage // benchmarks a whole restyle through Transitions' unexported stale flag

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/lantervale/ember/ui/internal/dom"
)

// pageOf builds src, an HTML page, as a tree under its html element, with
// the sheets of its style elements. Scripts and comments are left out.
func pageOf(tb testing.TB, src string) (*dom.Node, []*Sheet) {
	tb.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		tb.Fatal(err)
	}
	var sheets []*Sheet
	var build func(h *html.Node) *dom.Node
	build = func(h *html.Node) *dom.Node {
		var n *dom.Node
		if tag, ok := dom.TagNamed(h.Data); ok {
			n = dom.NewElement(tag)
		} else {
			n = dom.NewNamedElement(h.Data)
		}
		for _, a := range h.Attr {
			if a.Namespace == "" {
				n.SetAttr(a.Key, a.Val)
			}
		}
		for c := h.FirstChild; c != nil; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode:
				n.Append(dom.NewText(c.Data))
			case c.Type != html.ElementNode || c.Data == "script":
			case c.Data == "style":
				if c.FirstChild != nil {
					s, _ := Parse("page.css", c.FirstChild.Data)
					sheets = append(sheets, s)
				}
			default:
				n.Append(build(c))
			}
		}
		return n
	}
	for h := doc.FirstChild; h != nil; h = h.NextSibling {
		if h.Type == html.ElementNode {
			return build(h), sheets
		}
	}
	tb.Fatal("no html element")
	return nil, nil
}

// elementCount counts the elements under root, root among them.
func elementCount(root *dom.Node) int {
	count := 0
	root.Walk(func(n *dom.Node) bool {
		if !n.IsText() {
			count++
		}
		return true
	})
	return count
}

// restyleWhole styles root under sheets as a browser's Document does,
// then restyles all of it on every round, as a change of the media
// that crosses a rule's boundary does, and reports the cost per element.
func restyleWhole(b *testing.B, root *dom.Node, sheets []*Sheet) {
	b.Helper()
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)
	laidOut(root)
	count := elementCount(root)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tr.stale = true
		tr.Compute(root, sheets)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(count), "ns/element")
	b.ReportMetric(float64(count), "elements")
}

// BenchmarkRestylePage restyles the whole of the saved page
// EMBER_BENCH_PAGE names, as a Wikipedia article with its sheets
// inlined in style elements; skipped without it.
func BenchmarkRestylePage(b *testing.B) {
	path := os.Getenv("EMBER_BENCH_PAGE")
	if path == "" {
		b.Skip("EMBER_BENCH_PAGE names no saved page")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	root, sheets := pageOf(b, string(src))
	restyleWhole(b, root, sheets)
}

// article is a page made like a long Wikipedia article, of sections
// sections, and its sheet: design tokens on :root, rules keyed on the
// classes of html that the page has (.skin-day) and has not
// (.skin-night), menus, prose with links and references, infoboxes,
// lists with markers, icons drawn by ::before, and the combinators and
// pseudo-classes such a sheet reads.
func article(sections int) (string, string) {
	const kinds = 300
	var css strings.Builder
	css.WriteString(":root {")
	for i := range 200 {
		fmt.Fprintf(&css, " --token-%d: #%06x;", i, i*7919%0xffffff)
	}
	css.WriteString(" }\n")
	for i := range kinds {
		fmt.Fprintf(&css, ".skin-night .c-%d { color: var(--token-%d); }\n", i, i%200)
		fmt.Fprintf(&css, ".skin-day .c-%d { background-color: var(--token-%d); }\n", i, (i+1)%200)
		fmt.Fprintf(&css, ".feature-off .menu .c-%d, .page-%d .c-%d { margin: 2px; }\n", i, i, i)
		fmt.Fprintf(&css, "#side .c-%d:hover > a { text-decoration: underline; }\n", i)
	}
	css.WriteString(`html.skin-day body { font: 14px/1.6 sans-serif; }
.menu { display: flex; gap: 4px; list-style: none; }
.feature-a .menu > .menu-item a { padding: 2px 6px; color: var(--token-3); }
.menu-item + .menu-item { border-left: 1px solid #ccc; }
.link::before { content: ""; display: inline-block; width: 1em; height: 1em; background-color: currentColor; }
.content p { margin: 0.5em 0; }
.content p a:not(.new) { color: #36c; }
.content a.new { color: #d33; }
a[href^="#cite"] { white-space: nowrap; }
.reference::before { content: "["; }
.reference::after { content: "]"; }
.infobox { float: right; border: 1px solid #a2a9b1; border-collapse: collapse; }
.infobox th, .infobox td { padding: 0.2em 0.4em; vertical-align: top; }
.infobox tr:nth-child(2n) td { background-color: #f8f9fa; }
ol.references > li::marker { color: #555; }
.content h2 + p { margin-top: 0; }
.content :is(ul, ol) li { margin-bottom: 0.1em; }
.section > .heading .headline { font-size: 1.5em; }
custom-card .title { font-weight: bold; }
`)
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html class="client-js skin-day feature-a"><head><title>Article</title></head>` +
		`<body class="page"><div id="side"><ul class="menu">`)
	for i := range 40 {
		fmt.Fprintf(&b, `<li class="menu-item c-%d"><a class="link" href="/wiki/%d">Item %d</a></li>`, i%kinds, i, i)
	}
	b.WriteString(`</ul></div><main id="content" class="content">`)
	k := 0
	next := func() int { k++; return k % kinds }
	for s := range sections {
		fmt.Fprintf(&b, `<section class="section c-%d"><h2 class="heading" id="s%d">`, next(), s)
		fmt.Fprintf(&b, `<span class="headline">Section %d</span></h2>`, s)
		if s%3 == 0 {
			b.WriteString(`<table class="infobox"><tbody>`)
			for r := range 8 {
				fmt.Fprintf(&b, `<tr class="c-%d"><th>Key %d</th>`, next(), r)
				fmt.Fprintf(&b, `<td><a href="/wiki/k%d">Value</a> and text</td></tr>`, r)
			}
			b.WriteString(`</tbody></table>`)
		}
		for p := range 6 {
			fmt.Fprintf(&b, `<p class="c-%d">Text <b>bold</b> and <a href="/wiki/a%d">a link</a>, `, next(), p)
			b.WriteString(`<a class="new" href="/w/new">a new one</a> and <i>more</i> words`)
			fmt.Fprintf(&b, `<sup class="reference c-%d"><a href="#cite-%d">%d</a></sup>.</p>`, next(), p, p)
		}
		fmt.Fprintf(&b, `<ul class="c-%d">`, next())
		for range 5 {
			fmt.Fprintf(&b, `<li class="c-%d"><a href="/wiki/l">Item</a> <span class="c-%d">note</span></li>`, next(), next())
		}
		fmt.Fprintf(&b, `</ul><custom-card class="c-%d"><div class="title">Card</div></custom-card></section>`, next())
	}
	b.WriteString(`<ol class="references">`)
	for r := range sections * 6 {
		fmt.Fprintf(&b, `<li id="cite-%d"><span class="c-%d">`, r, next())
		b.WriteString(`<a href="/wiki/r">Source</a>, a reference.</span></li>`)
	}
	b.WriteString(`</ol></main></body></html>`)
	return b.String(), css.String()
}

// BenchmarkRestyleArticle restyles the whole of a page made like a long
// Wikipedia article (article) of about 6,000 elements.
func BenchmarkRestyleArticle(b *testing.B) {
	root, s := articlePage(b)
	restyleWhole(b, root, []*Sheet{s})
}

// BenchmarkRestyleArticleRootClass restyles the article under a class
// of its root toggled on each round (its night skin, whose rules read it
// on every element): the subtree restyled for a class change of an
// ancestor, as a page switching its theme or its menu does, and the
// share of its elements the cache answered.
func BenchmarkRestyleArticleRootClass(b *testing.B) {
	root, s := articlePage(b)
	sheets := []*Sheet{s}
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)
	laidOut(root)
	count := elementCount(root)
	b.ReportAllocs()
	b.ResetTimer()
	night := false
	for b.Loop() {
		night = !night
		if night {
			root.AddClass("skin-night")
		} else {
			root.RemoveClass("skin-night")
		}
		tr.Compute(root, sheets)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(count), "ns/element")
	b.ReportMetric(float64(tr.Restyled())/float64(b.N), "restyled/round")
	b.ReportMetric(100*float64(tr.Cached())/float64(tr.Restyled()), "%cached")
}

// articlePage is article's page of 60 sections, built, with its sheet.
func articlePage(b *testing.B) (*dom.Node, *Sheet) {
	b.Helper()
	page, sheet := article(60)
	root, _ := pageOf(b, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		b.Fatal(warnings(warns))
	}
	return root, s
}
