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

const cutHolder = heldAbsolutes + `
.above {
  height: 50px;
}
.moved {
  position: relative;
  left: 7px;
  top: 3px;
}
.end {
  position: absolute;
  bottom: 0;
  right: 0;
  width: 10px;
  height: 10px;
}
.still {
  position: absolute;
  width: 10px;
  height: 10px;
}`

// placedInCut is where placed goes in a page of a block 50 tall, then a line opening on a
// box 40 wide and the inline element holder, which kids cut.
func placedInCut(placed *ui.Node, holder ui.Arg, kids ...ui.Arg) geom.Rect {
	d := usual.Document(css.CSS(cutHolder))
	d.Body().Append(
		html.Div(ui.Class("above")),
		html.Div(
			html.Span(ui.Class("before")),
			html.Span(append([]ui.Arg{holder, ui.Text("x")}, kids...)...),
		),
	)
	d.Layout(geom.V2(400, 300))
	at, _ := d.BoxOf(placed)

	return at
}

func TestAnAbsoluteBoxInABlockGoesToThePositionedInlineTheBlockCuts(t *testing.T) {
	t.Parallel()
	inBlock := func(placed *ui.Node) ui.Arg { return html.Div(ui.Text("y"), placed) }

	for name, c := range map[string]struct {
		class, holder string
		want          geom.Vec2
	}{
		"at the start of its first line": {"placed", "holder", geom.V2(40, 50)},
		"moved with it":                  {"placed", "moved", geom.V2(47, 53)},
		"past one that is not":           {"placed", "plain", geom.V2(0, 0)},
	} {
		placed := html.Div(ui.Class(c.class))
		at := placedInCut(placed, ui.Class(c.holder), inBlock(placed), ui.Text("z"))

		assert.InDelta(t, c.want.X, at.X, 0.01, name)
		assert.InDelta(t, c.want.Y, at.Y, 4, name)
	}
}

func TestAnAbsoluteBoxInAPartOfACutInlineGoesToTheWholeInline(t *testing.T) {
	t.Parallel()
	placed := html.Div(ui.Class("placed"))

	at := placedInCut(placed, ui.Class("holder"), html.Div(ui.Text("y")), ui.Text("z"), placed)

	assert.InDelta(t, 40, at.X, 0.01, "the start of the first part, not of the last")
	assert.InDelta(t, 50, at.Y, 4)
}

func TestTheEndOfACutInlineIsItsLastLines(t *testing.T) {
	t.Parallel()
	first := html.Div(ui.Class("end"))
	last := html.Div(ui.Class("end"))

	at := placedInCut(first, ui.Class("holder"), html.Div(ui.Text("y"), first), ui.Text("z"))
	alone := placedInCut(last, ui.Class("holder"), html.Div(ui.Text("y"), last))

	assert.Greater(t, at.Y+at.H, float32(50+20+20), "on the line after the block")
	assert.InDelta(t, 50+20+20, alone.Y+alone.H, 4, "under the block where no line follows it")
}

func TestAnAbsoluteBoxWithoutInsetsMovesWithTheInlineItsBlockCuts(t *testing.T) {
	t.Parallel()
	still := html.Div(ui.Class("still"))
	moved := html.Div(ui.Class("still"))

	at := placedInCut(still, ui.Class("holder"), html.Div(still))
	shifted := placedInCut(moved, ui.Class("moved"), html.Div(moved))

	assert.InDelta(t, at.X+7, shifted.X, 0.01)
	assert.InDelta(t, at.Y+3, shifted.Y, 0.01)
}
