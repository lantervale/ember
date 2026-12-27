package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func TestARootsFontMovesItsUnitsPastAnElementWithAFontOfItsOwn(t *testing.T) {
	const start = "font-size: 16px; line-height: 2"

	for name, c := range map[string]struct {
		width, root   string
		before, after float32
	}{
		"rem, a quarter of a pixel":                   {"10rem", "font-size: 16.25px; line-height: 2", 160, 162.5},
		"rem, a new size":                             {"10rem", "font-size: 20px; line-height: 2", 160, 200},
		"rlh, a new line height":                      {"5rlh", "font-size: 16px; line-height: 3", 160, 240},
		"em, which the root's own font does not move": {"10em", "font-size: 20px; line-height: 2", 100, 100},
	} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(""))
			inner := html.Div(css.Style("width: " + c.width))
			barrier := html.Div(css.Style("font-size: 10px; line-height: 1"), html.Div(inner))
			d.Body().Append(barrier)
			root := d.Body().Parent()

			css.SetStyle(root, start)
			d.Layout(geom.V2(400, 300))
			before, ok := d.BoxOf(inner)
			require.True(t, ok)
			assert.InDelta(t, c.before, before.W, 0.01)

			css.SetStyle(root, c.root)
			d.Layout(geom.V2(400, 300))
			after, _ := d.BoxOf(inner)
			assert.InDelta(t, c.after, after.W, 0.01)
		})
	}
}
