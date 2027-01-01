package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// TestAFlexColumnGivesAPictureItsShareOfTheRoom sets an svg in columns as wide as their content: it
// asks for 300 points, and a column in a narrower room is as wide as the room, as in Chrome.
func TestAFlexColumnGivesAPictureItsShareOfTheRoom(t *testing.T) {
	for _, c := range []struct {
		room, size    string
		column, drawn float64
	}{
		{"20px", "width: 100%", 20, 20},
		{"20px", "width: 50%", 20, 10},
		{"20px", "max-width: 100%", 20, 20},
		{"20px", "", 300, 300},
		{"400px", "width: 100%", 300, 300},
		{"400px", "width: 50%", 300, 150},
	} {
		d := usual.Document()
		picture := html.Svg("", css.Style(c.size))
		column := html.Div(css.Style("display: inline-flex; flex-direction: column"), picture)
		d.Body().Append(html.Div(css.Style("width: "+c.room), column))

		d.Layout(geom.V2(800, 600))

		assert.InDelta(t, c.column, d.BorderBox(column).W, 0.01, "the column, %s | %s", c.room, c.size)
		assert.InDelta(t, c.drawn, d.BorderBox(picture).W, 0.01, "the picture, %s | %s", c.room, c.size)
	}
}
