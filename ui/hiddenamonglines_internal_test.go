package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestAHiddenElementBreaksNoLineBesideABlock lays the same words out with a hidden element
// among them and without, in a block that holds another block too.
func TestAHiddenElementBreaksNoLineBesideABlock(t *testing.T) {
	size := geom.V2(400, 300)
	for name, hidden := range map[string][]Arg{
		"nothing":       nil,
		"a hidden div":  {element(dom.Div, Class("gone"), Text("hidden"))},
		"a hidden span": {element(dom.Span, Class("gone"), Text("hidden"))},
	} {
		d := usualDocument(sheetText(`body { margin: 0; } .gone { display: none; }`))
		before, after := element(dom.Span, Text("before ")), element(dom.Span, Text("after"))
		held := append([]Arg{before}, hidden...)
		held = append(held, after, element(dom.Div, Text("a block")))
		d.Body().Append(element(dom.Div, held...))

		d.Layout(size)

		assert.Equal(t, d.BorderBox(before).Y, d.BorderBox(after).Y, name)
		assert.Equal(t, d.BorderBox(before).X+d.BorderBox(before).W, d.BorderBox(after).X, name)
	}
}
