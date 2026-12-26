package cascade_test

import (
	"os"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/rules"
)

// BenchmarkMeasureArticle measures what the article page's elements ask
// of a restyle; its metrics, not its time, are the point.
func BenchmarkMeasureArticle(b *testing.B) {
	root, sheet := articlePage(b)
	sheets := []*rules.Sheet{sheet}

	var m cascade.StyleMeasure
	for b.Loop() {
		m = cascade.MeasureStyles(b, root, sheets)
	}

	m.Report(b)
}

// BenchmarkMeasurePage measures the saved page EMBER_BENCH_PAGE names,
// as BenchmarkRestylePage restyles it; skipped without it.
func BenchmarkMeasurePage(b *testing.B) {
	path := os.Getenv("EMBER_BENCH_PAGE")
	if path == "" {
		b.Skip("EMBER_BENCH_PAGE names no saved page")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	root, sheets := pageOf(b, string(src))

	var m cascade.StyleMeasure
	for b.Loop() {
		m = cascade.MeasureStyles(b, root, sheets)
	}

	m.Report(b)
	b.Logf("%s: %d elements", strings.TrimSuffix(path, ".html"), m.Elements)
}
