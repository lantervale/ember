package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestColumnsCutTheRoomAboveTheItemsOfAFlexContainer puts the items at the container's end: the room that
// leaves above them is no edge of it, and the container starts in the column it follows a block in.
func TestColumnsCutTheRoomAboveTheItemsOfAFlexContainer(t *testing.T) {
	d := usual.Document(css.CSS(`
		body {
			margin: 0;
		}

		.columns {
			column-count: 4;
			column-gap: 0;
			column-fill: auto;
			width: 100px;
			height: 100px;
		}

		.flex {
			display: flex;
			flex-direction: column;
			justify-content: end;
			height: 340px;
			border: 5px solid;
		}

		.flex > div {
			height: 50px;
		}
	`))
	flex := html.Div(ui.Class("flex"), html.Div(), html.Div())
	before := html.Div(css.Style("height: 50px"))
	d.Body().Append(html.Div(ui.Class("columns"), before, flex))

	d.Layout(geom.V2(800, 600))

	parts := d.BoxRects(flex)
	require.Len(t, parts, 4)
	assert.Equal(t, geom.Rect{X: 0, Y: 50, W: 25, H: 50}, parts[0])
}
