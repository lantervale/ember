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

// A form control that is a block is as wide as it is inline.
func TestABlockControlIsAsWideAsInline(t *testing.T) {
	t.Parallel()

	for name, control := range map[string]func(...ui.Arg) *ui.Node{
		"textarea": html.Textarea,
		"input":    html.Input,
		"select":   html.Select,
		"button":   html.Button,
	} {
		inline := control()
		block := control(css.Style("display: block"))
		doc := usual.Document()
		doc.Body().Append(
			html.Div(inline),
			html.Div(block),
		)
		doc.Layout(geom.V2(500, 400))

		assert.InDelta(t, doc.BorderBox(inline).W, doc.BorderBox(block).W, 0.01, name)
	}
}
