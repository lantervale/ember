package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// A grid longhand transitioned from its initial value, allowed to be discrete, shows that
// value until halfway, as Chrome in WPT's grid-no-interpolation.
func TestAGridLonghandTransitionsFromItsInitialValue(t *testing.T) {
	cases := []struct{ name, value, before string }{
		{"grid-auto-rows", "123px", "auto"},
		{"grid-auto-columns", "123px", "auto"},
		{"grid-auto-flow", "column", "row"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			box := html.Div()
			d := usual.Document()
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			css.SetStyle(box, c.name+": "+c.value+"; transition: all 100s linear -30s allow-discrete")
			value, _ := css.ComputedValue(d, box, c.name)

			assert.Equal(t, c.before, value)
		})
	}
}
