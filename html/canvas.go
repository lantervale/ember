package html

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/control"
)

// Canvas is a canvas element the game draws with draw, in its content box:
// c's origin is the box's top-left and c.Size() its size in points,
// clipped to it. Its width and height attributes are its natural size,
// 300 by 150 without them, which CSS sizes as an img's. draw runs when the
// canvas is first shown, after Invalidate, and when its box moves or
// resizes; otherwise its last drawing is kept, and never while it isn't
// shown. An ancestor's opacity below 1 fades it with all the ancestor
// holds, as one picture.
// Exported for Chrome, it shows ember's own snapshot of its content box,
// which holds whatever ember painted over it there too.
func Canvas(draw func(c *twod.Canvas), args ...ui.Arg) *ui.Node {
	n := element(dom.Canvas, args)
	dom.Data(n).SetCanvas(&control.Canvas{Draw: draw})
	return n
}
