package css_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// readAlike checks that each value read alone is the one ComputedStyle, which works the
// cascade out, gives with the others, and returns them.
func readAlike(t *testing.T, d *ui.Document, n *ui.Node) map[string]string {
	t.Helper()
	read := map[string]string{}
	for _, property := range css.ComputedStyle(d, n) {
		value, known := css.ComputedValue(d, n, property.Name)

		assert.True(t, known, property.Name)
		assert.Equal(t, property.Value, value, property.Name)
		read[property.Name] = value
	}

	return read
}

// A value read alone follows the element: in the top layer and out of it, changed and
// not laid out since, hidden, out of the document.
func TestAValueReadAloneFollowsItsElement(t *testing.T) {
	d := usual.Document()
	css.AddSheet(d, `
dialog {
	position: relative;
	overflow-y: hidden;
}

.shut {
	display: none;
}

.late {
	position: sticky;
	opacity: 0.25;
	visibility: hidden;
}
`)
	inside := html.Div(ui.Class("inside"))
	dialog := html.Dialog(inside)
	d.Body().Append(dialog)
	d.Layout(geom.V2(400, 300))

	shut := readAlike(t, d, dialog)
	assert.Equal(t, "relative", shut["position"])
	readAlike(t, d, inside)

	d.ShowModal(dialog)
	shown := readAlike(t, d, dialog)
	assert.Equal(t, "absolute", shown["position"], "in the top layer, before a frame")
	assert.Equal(t, "auto", shown["overflow-x"], "beside a hidden axis")
	d.Layout(geom.V2(400, 300))
	readAlike(t, d, dialog)

	inside.AddClass("late")
	late := readAlike(t, d, inside)
	assert.Equal(t, "sticky", late["position"], "changed since the frame")
	assert.Equal(t, "0.25", late["opacity"])

	d.Close(dialog, "")
	readAlike(t, d, dialog)
	dialog.AddClass("shut")
	readAlike(t, d, dialog)
	readAlike(t, d, inside)

	dialog.Remove()
	readAlike(t, d, dialog)
	readAlike(t, d, inside)
}

// Reading a keyword the style holds works no cascade out: on an element of many custom
// properties, after a change, it allocates no more than reading one of those.
//
// Not parallel: AllocsPerRun refuses a parallel test.
func TestReadingAHeldValueWorksOutNoCascade(t *testing.T) {
	const many, slack = 300, 2

	var tokens strings.Builder
	for i := range many {
		fmt.Fprintf(&tokens, "\t--token-%d: %dpx;\n", i, i)
	}
	d := usual.Document()
	css.AddSheet(d, "html {\n"+tokens.String()+"}\n\n.box {\n\t--own: 1px;\n\tposition: relative;\n}\n")
	box, beside := html.Div(ui.Class("box")), html.Div()
	d.Body().Append(box, beside)
	d.Layout(geom.V2(400, 300))

	turn := 0
	allocatedBy := func(name string) float64 {
		return testing.AllocsPerRun(50, func() {
			turn++
			beside.SetAttr("data-turn", []string{"odd", "even"}[turn%2])
			_, known := css.ComputedValue(d, box, name)
			require.True(t, known)
		})
	}

	custom := allocatedBy("--own")
	for _, name := range []string{"position", "overflow-x", "overflow-y", "visibility", "z-index", "opacity", "display"} {
		assert.LessOrEqual(t, allocatedBy(name), custom+slack, name)
	}
	t.Logf("allocations: a custom property %v, position %v, min-width %v",
		custom, allocatedBy("position"), allocatedBy("min-width"))
}
