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

const heldAbsolutes = `
body {
  margin: 0;
  font-size: 10px;
  line-height: 20px;
}
.before {
  display: inline-block;
  width: 40px;
}
.holder {
  position: relative;
}
.block {
  display: inline-block;
  width: 30px;
}
.placed {
  position: absolute;
  top: 0;
  left: 0;
  width: 10px;
  height: 10px;
}`

func placedIn(holder ui.Arg) geom.Rect {
	placed := html.Div(ui.Class("placed"))
	d := usual.Document(css.CSS(heldAbsolutes))
	d.Body().Append(html.Div(
		html.Span(ui.Class("before")),
		html.Span(
			holder,
			html.Span(ui.Class("block"), ui.Text("x"), placed),
		),
	))
	d.Layout(geom.V2(400, 300))
	at, _ := d.BoxOf(placed)

	return at
}

func TestAnAbsoluteBoxInAnInlineBlockIsPlacedInThePositionedSpanRoundIt(t *testing.T) {
	t.Parallel()

	at := placedIn(ui.Class("holder"))

	assert.InDelta(t, 40, at.X, 0.01)
}

func TestAnAbsoluteBoxInAnInlineBlockGoesToThePageWhereNoSpanIsPositioned(t *testing.T) {
	t.Parallel()

	at := placedIn(ui.Class("plain"))

	assert.InDelta(t, 0, at.X, 0.01)
}
