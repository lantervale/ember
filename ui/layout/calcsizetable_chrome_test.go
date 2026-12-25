//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestCalcSizeSizesOfTablePartsLayOutAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
table { margin: 2px 0; border-spacing: 0; }
td { background: #ddd; padding: 3px; }
`))
	for _, s := range []string{"height: calc-size(auto, size + 20px)", "height: calc-size(auto, size * 2)",
		"width: calc-size(auto, size + 30px)", "width: calc-size(fit-content, size * 2)"} {
		d.Body().Append(
			ui.Table(ui.Tr(ui.Td(css.Style(s), ui.Text("Two words")), ui.Td(ui.Text("Other")))),
			ui.Table(ui.Tr(css.Style(s), ui.Td(ui.Text("Two words")), ui.Td(ui.Text("Other")))),
			ui.Table(css.Style(s), ui.Tr(ui.Td(ui.Text("Two words")), ui.Td(ui.Text("Other")))),
		)
	}
	r := uichrome.Match(t, d, geom.V2(800, 1000))
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}
