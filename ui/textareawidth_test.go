package ui_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// The columns of a textarea end on a whole pixel, as the characters of an input do.
func TestTheColumnsOfATextareaEndOnAWholePixel(t *testing.T) {
	t.Parallel()

	for _, cols := range []string{"1", "3", "20", "41"} {
		doc := usual.Document(css.CSS(`textarea { font: 13.3333px Go; padding: 0; border: 0; overflow: hidden; }`))
		area := html.Textarea(ui.Attr("cols", cols))
		doc.Body().Append(area)
		doc.Layout(geom.V2(800, 400))

		width := float64(doc.BorderBox(area).W)
		assert.InDelta(t, math.Round(width), width, 0, "%s columns", cols)
	}
}
