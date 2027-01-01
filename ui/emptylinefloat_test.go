package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A line of nothing but a br stays beside a float wider than the block, which leaves it no
// room but takes none it needs; an indent is room it needs.
func TestALineOfABrStaysBesideAFloatWiderThanItsBlock(t *testing.T) {
	t.Parallel()

	for indent, height := range map[string]float32{"0": 40, "10px": 52} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; width: 100px; font: 16px/20px Go; text-indent: ` + indent + `; }
			b { float: left; width: 120px; height: 12px; }
		`))
		text := html.P(html.B(), html.Br(), ui.Text("go on"))
		doc.Body().Append(text)
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, height, doc.BorderBox(text).H, 0.01, indent)
	}
}
