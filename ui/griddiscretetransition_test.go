package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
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
			box := ui.Div()
			d := ui.NewDocument()
			d.Body().Append(box)
			d.Layout(geom.V2(800, 600))

			box.SetStyle(c.name + ": " + c.value + "; transition: all 100s linear -30s allow-discrete")
			value, _ := d.ComputedValue(box, c.name)

			assert.Equal(t, c.before, value)
		})
	}
}
