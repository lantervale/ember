//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// TestLatinLinesWrappingInAnRTLParagraphMatchChrome has every piece of a wrapping
// line at an even level, the spaces at its end alone at the paragraph's odd one:
// they hang at the line's end, on the left, in Chrome and in ember.
func TestLatinLinesWrappingInAnRTLParagraphMatchChrome(t *testing.T) {
	spans := func(ws string) *ui.Node {
		return html.P(css.Style("direction: rtl; width: 110px; font-size: 16px; white-space: "+ws),
			html.Span(ui.Text("alpha")), ui.Text("  "),
			html.Span(ui.Text("beta   ")), ui.Text("    "),
			html.Span(ui.Text("gamma")))
	}
	tabs := html.P(css.Style("direction: rtl; width: 110px; font-size: 16px; white-space: pre-wrap"),
		html.Span(ui.Text("alpha")), ui.Text("\t"),
		html.Span(ui.Text("beta\t")), ui.Text("\t"),
		html.Span(ui.Text("gamma")))
	d := page(spans("normal"), spans("pre-wrap"), tabs)
	css.AddSheet(d, "span { padding: 0 3px }")
	size := geom.V2(800, 600)
	r := uichrome.Match(t, d, size)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
	matchSpanFragments(t, d, size)
}
