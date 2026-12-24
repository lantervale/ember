package css //nolint:testpackage // benchmarks a whole restyle through Transitions' unexported stale flag

import (
	"os"
	"testing"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/testpages"
)

// pageOf is src, an HTML page, built, with the sheets of its style elements.
func pageOf(tb testing.TB, src string) (*dom.Node, []*Sheet) {
	tb.Helper()
	root, texts := testpages.Built(tb, src)
	var sheets []*Sheet
	for _, text := range texts {
		sheet, _ := Parse("page.css", text)
		sheets = append(sheets, sheet)
	}

	return root, sheets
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
	count := testpages.ElementCount(root)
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
	count := testpages.ElementCount(root)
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
	page, sheet := testpages.Article(60)
	root, _ := testpages.Built(b, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		b.Fatal(warnings(warns))
	}
	return root, s
}
