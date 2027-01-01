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

// What a meter and a progress hold is for browsers that know neither: it takes no room, in
// the control and round it, and is not drawn.
func TestAMeterAndAProgressShowNothingTheyHold(t *testing.T) {
	t.Parallel()

	controls := map[string]func(...ui.Arg) *ui.Node{"meter": html.Meter, "progress": html.Progress}
	for name, control := range controls {
		doc := usual.Document(css.CSS(`body { margin: 0; font: 40px/50px Go; }`))
		word := html.B(ui.Text("half"))
		empty := html.P(control(ui.Value("0.5")))
		full := html.P(control(ui.Value("0.5"), ui.Text("one"), html.Br(), word))
		doc.Body().Append(empty, full)
		doc.Layout(geom.V2(400, 400))

		assert.InDelta(t, doc.BorderBox(empty).H, doc.BorderBox(full).H, 0.01, name)
		assert.Zero(t, doc.BorderBox(word), name)
	}
}
