package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestAComputedFontWeightIsANumber(t *testing.T) {
	for _, c := range []struct{ parent, declared, want string }{
		{"400", "normal", "400"},
		{"400", "bold", "700"},
		{"300", "bolder", "400"},
		{"600", "lighter", "400"},
		{"400", "calc(100 + 100)", "200"},
		{"400", "calc(-100)", "1"},
		{"400", "calc(600 + 700)", "1000"},
	} {
		child := html.Div(css.Style("font-weight: " + c.declared))
		parent := html.Div(css.Style("font-weight: "+c.parent), child)
		d := usual.Document()
		d.Body().Append(parent)
		d.Layout(geom.V2(800, 600))

		got, _ := css.ComputedValue(d, child, "font-weight")

		assert.Equal(t, c.want, got, c.declared+" under "+c.parent)
	}
}
