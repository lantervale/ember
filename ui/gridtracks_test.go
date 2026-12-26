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

// laidOutTracks are the columns and the rows a box styled by style reads
// once laid out.
func laidOutTracks(t *testing.T, style string, items ...ui.Arg) (string, string) {
	t.Helper()
	box := html.Div(append([]ui.Arg{css.Style(style)}, items...)...)
	d := usual.Document(css.CSS("body { margin: 0 }"))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	columns, _ := css.ComputedValue(d, box, "grid-template-columns")
	rows, _ := css.ComputedValue(d, box, "grid-template-rows")
	return columns, rows
}

func TestAGridsTemplateReadsAsItsLaidOutTracks(t *testing.T) {
	item := html.Div(css.Style("height: 10px"))
	columns, rows := laidOutTracks(t, "display: grid; width: 400px; grid-template-columns: [a] 100px [b] 1fr [c]", item)

	assert.Equal(t, "[a] 100px [b] 300px [c]", columns)
	assert.Equal(t, "10px", rows, "an implicit row as laid out")
}

func TestAGridWithoutTracksReadsNone(t *testing.T) {
	columns, rows := laidOutTracks(t, "display: grid")

	assert.Equal(t, "none", columns)
	assert.Equal(t, "none", rows)
}

func TestABlocksTemplateReadsAsDeclared(t *testing.T) {
	columns, _ := laidOutTracks(t, "display: block; grid-template-columns: 100px 1fr")

	assert.Equal(t, "100px 1fr", columns)
}
