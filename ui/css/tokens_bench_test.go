package css //nolint:testpackage // benchmarks a whole restyle, and reads what the caches answered

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/dom"
)

// tokenSheet is the sheet of an application built on design tokens, as
// GitHub's is: base tokens, tokens of meaning made of them for each theme,
// tokens of components made of those, and rules whose declarations nearly
// all read one.
func tokenSheet() string {
	var css strings.Builder
	css.WriteString(":root {\n")
	for i := range 120 {
		fmt.Fprintf(&css, "--base-color-%d: #%06x;\n", i, i*7919%0xffffff)
	}
	for i := range 24 {
		fmt.Fprintf(&css, "--base-size-%d: %dpx;\n", i, i*2)
	}
	css.WriteString("}\n")
	for t, theme := range []string{"light", "dark"} {
		fmt.Fprintf(&css, "[data-theme=%s] {\n", theme)
		for i := range 60 {
			fmt.Fprintf(&css, "--color-%d: var(--base-color-%d);\n", i, i+60*t)
		}
		css.WriteString("}\n")
	}
	css.WriteString(":root {\n")
	for i := range tokenKinds {
		fmt.Fprintf(&css, "--part-%d-fg: var(--color-%d);\n", i, i)
		fmt.Fprintf(&css, "--part-%d-bg: var(--color-%d, white);\n", i, (i+7)%60)
		fmt.Fprintf(&css, "--part-%d-pad: var(--base-size-%d);\n", i, i%12)
	}
	css.WriteString("}\n")
	for i := range tokenKinds {
		fmt.Fprintf(&css, `.part-%[1]d {
	color: var(--part-%[1]d-fg);
	background-color: var(--part-%[1]d-bg);
	padding: var(--part-%[1]d-pad) calc(var(--part-%[1]d-pad) * 2);
	border: 1px solid var(--color-%[2]d);
	border-radius: var(--base-size-3);
	width: var(--part-%[1]d-width, auto);
	min-height: var(--base-size-%[3]d);
	gap: var(--base-size-4);
	font-size: var(--base-size-%[4]d);
	line-height: calc(var(--base-size-%[4]d) * 1.5);
}
`, i, (i+11)%60, i%20, 6+i%3)
	}
	css.WriteString(`.bar {
	width: var(--done);
	height: var(--base-size-2);
	background-color: var(--color-9);
}
`)

	return css.String()
}

// tokenKinds is how many components the page of design tokens has.
const tokenKinds = 40

// tokenPage is a page of cards styled by tokenSheet. With own, each card
// has a token of its own in its style attribute, how much of it is done,
// which its bar reads and all it holds inherits.
func tokenPage(cards int, own bool) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html data-theme="light"><body>`)
	k := 0
	next := func() int { k++; return k % tokenKinds }
	for i := range cards {
		done := ""
		if own {
			done = fmt.Sprintf(` style="--done: %d.%d%%"`, i%100, i/100)
		}
		fmt.Fprintf(&b, `<section class="part-%d"%s><header class="part-%d">`, next(), done, next())
		fmt.Fprintf(&b, `<b class="part-%d">Card</b><i class="part-%d">3</i></header>`, next(), next())
		for range 4 {
			fmt.Fprintf(&b, `<p class="part-%d">Text <span class="part-%d">label</span></p>`, next(), next())
		}
		b.WriteString(`<div class="bar"></div></section>`)
	}
	b.WriteString(`</body></html>`)

	return b.String()
}

// tokens is the page of design tokens, built, with its sheet.
func tokens(tb testing.TB, own bool) (*dom.Node, []*Sheet) {
	tb.Helper()
	root, _ := pageOf(tb, tokenPage(400, own))
	s, warns := Parse("tokens.css", tokenSheet())
	require.Empty(tb, warns)

	return root, []*Sheet{s}
}

// tokenStyles are a Transitions that has styled root as a Document does.
func tokenStyles(root *dom.Node, sheets []*Sheet) *Transitions {
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.ScrollingViewport()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)
	laidOut(root)

	return tr
}

func TestThePageOfDesignTokensIsOne(t *testing.T) {
	root, sheets := tokens(t, true)
	tokenStyles(root, sheets)

	late, all := 0, 0
	for _, r := range sheets[0].Rules {
		for _, d := range r.Declarations() {
			if strings.HasPrefix(d.Name(), "--") {
				continue
			}
			all++
			if hasVar(sourceOf(&d).value) {
				late++
			}
		}
	}
	assert.Equal(t, all, late, "every declaration that is no token reads one")
	assert.Greater(t, elementCount(root), 5000)

	widths := map[float32]bool{}
	root.Walk(func(n *dom.Node) bool {
		if n.HasClass("bar") {
			widths[dom.Data(n).Style.Size.Width.Percent] = true
		}
		return true
	})
	assert.Len(t, widths, 400, "each bar is as wide as its own token says")
}

// BenchmarkRestyleTokens computes every element of a page of design tokens
// that all hold the same ones. The style cache is off: it would answer
// nearly all of them, and leave no var() to measure.
func BenchmarkRestyleTokens(b *testing.B) {
	cacheOff = true
	b.Cleanup(func() { cacheOff = false })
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
	count := elementCount(root)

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
