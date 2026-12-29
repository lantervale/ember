// Package testpages holds the pages the tests and the benchmarks of styling are run
// on, as text: neither the engine nor the stylesheet language reads them here, so the
// tests of both may.
package testpages

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/lantervale/ember/internal/dom"
)

// Built builds src, an HTML page, as a tree under its html element, with the
// texts of its style elements. Scripts and comments are left out.
func Built(tb testing.TB, src string) (*dom.Node, []string) {
	tb.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		tb.Fatal(err)
	}
	var sheets []string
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
					sheets = append(sheets, c.FirstChild.Data)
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

// ElementCount counts the elements under root, root among them.
func ElementCount(root *dom.Node) int {
	count := 0
	dom.Walk(root, func(n *dom.Node) bool {
		if !n.IsText() {
			count++
		}
		return true
	})
	return count
}
