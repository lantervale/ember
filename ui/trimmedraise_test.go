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

// A trimmed first line keeps its place whatever its drop cap is raised by: the room of the
// raise is trimmed with the line's top.
func TestATrimTakesTheRaiseOfADropCap(t *testing.T) {
	t.Parallel()

	doc := usual.Document(css.CSS(`
		body { margin: 0; }
		p { margin: 0; width: 300px; font: 16px/20px Go; text-box: trim-start cap alphabetic; }
		.raised::first-letter { initial-letter: 3 1; }
	`))
	plain, raised := html.Span(ui.Text("text")), html.Span(ui.Text("text"))
	first := html.P(ui.Text("Xe "), plain)
	second := html.P(ui.Class("raised"), ui.Text("Xe "), raised)
	doc.Body().Append(first, second)
	doc.Layout(geom.V2(400, 400))

	inFirst := doc.BorderBox(plain).Y - doc.BorderBox(first).Y
	inSecond := doc.BorderBox(raised).Y - doc.BorderBox(second).Y

	assert.InDelta(t, inFirst, inSecond, 0.01)
	assert.InDelta(t, doc.BorderBox(first).H, doc.BorderBox(second).H, 0.01)
}
