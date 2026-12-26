package testpages

import (
	"fmt"
	"strings"
)

// Article is a page made like a long Wikipedia article, of sections
// sections, and its sheet: design tokens on :root, rules keyed on the
// classes of html that the page has (.skin-day) and has not
// (.skin-night), menus, prose with links and references, infoboxes,
// lists with markers, icons drawn by ::before, and the combinators and
// pseudo-classes such a sheet reads.
func Article(sections int) (string, string) {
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
