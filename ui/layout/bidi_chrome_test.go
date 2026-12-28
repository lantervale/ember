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

// TestSpansBidiSplitsMatchChrome has Chrome and ember lay out inline
// elements whose content bidi reorders around text outside them, and
// compares each part of each with Chrome's getClientRects.
func TestSpansBidiSplitsMatchChrome(t *testing.T) {
	d := page(
		html.P(html.Span(css.Style("border: 2px solid; padding: 0 5px; margin: 0 3px"), ui.Text("AAA BBB\u202eIII HHH")),
			ui.Text("FFF EEE\u202cJJJ")),
		html.P(css.Style("width: 120px"), html.Span(css.Style("border-left: 4px solid; padding-right: 6px"),
			ui.Text("one two\u202ethree four five\u202c six"))),
		html.P(ui.Attr("dir", "rtl"), html.Span(css.Style("border: 3px solid; margin-left: 4px"), ui.Text("abc "),
			html.Span(ui.Attr("dir", "ltr"), ui.Text("def")))),
		html.P(css.Style("width: 90px"), ui.Text("ab "), html.Span(ui.Attr("dir", "rtl"),
			css.Style("border: 2px solid; padding: 0 3px"), ui.Text("abc def ghi"))),
	)
	size := geom.V2(800, 600)
	r := uichrome.Match(t, d, size)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
	matchSpanFragments(t, d, size)
}
