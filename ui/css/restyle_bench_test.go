package css //nolint:testpackage // benchmarks a whole restyle through Transitions' unexported stale flag

import (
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
