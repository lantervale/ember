package cascade_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/testpages"
)

// tokens is the page of design tokens, built, with its sheet.
func tokens(tb testing.TB, own bool) (*dom.Node, []*rules.Sheet) {
	tb.Helper()
	root, _ := testpages.Built(tb, testpages.TokenPage(400, own))
	s, warns := css.Parse("tokens.css", testpages.TokenSheet())
	require.Empty(tb, warns)

	return root, []*rules.Sheet{s}
}

// tokenStyles are a Transitions that has styled root as a Document does.
func tokenStyles(root *dom.Node, sheets []*rules.Sheet) *cascade.Transitions {
	tr := cascade.NewUsualTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)
	laidOut(root)

	return tr
}

// BenchmarkRestyleTokens computes every element of a page of design tokens
// that all hold the same ones. The style cache is off: it would answer
// nearly all of them, and leave no var() to measure.
func BenchmarkRestyleTokens(b *testing.B) {
	cascade.SetCacheOff(true)
	b.Cleanup(func() { cascade.SetCacheOff(false) })
	root, sheets := tokens(b, false)
	restyleWhole(b, root, sheets)
}

// BenchmarkRestyleOwnTokens restyles the same page when each card sets a
// token of its own, so no card shares a value or a style with another.
func BenchmarkRestyleOwnTokens(b *testing.B) {
	root, sheets := tokens(b, true)
	restyleWhole(b, root, sheets)
}

// BenchmarkRestyleTokensTheme restyles the page under its theme changed on
// each round, which gives every token another value. The style cache
// answers most of it, as it does for a real page.
func BenchmarkRestyleTokensTheme(b *testing.B) {
	root, sheets := tokens(b, false)
	tr := tokenStyles(root, sheets)
	count := testpages.ElementCount(root)

	themes := []string{"dark", "light"}
	round := 0
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		root.SetAttr("data-theme", themes[round%2])
		tr.Compute(root, sheets)
		round++
	}

	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(count), "ns/element")
	b.ReportMetric(float64(tr.Restyled())/float64(b.N), "restyled/round")
	b.ReportMetric(100*float64(tr.Cached())/float64(tr.Restyled()), "%cached")
}
