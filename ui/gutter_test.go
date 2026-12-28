package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const shrinkToFit = "position: absolute; left: 20px; top: 40px; display: flex; flex-direction: column; min-width: 120px"

// scrollingPanel is a box as wide as its content, positioned, holding a
// body of twenty lines that scrolls once the box is held short.
func scrollingPanel(style string) (*ui.Document, *ui.Node) {
	var lines []ui.Arg
	for i := range 20 {
		lines = append(lines,
			html.P(css.Style("margin: 0; white-space: nowrap"), ui.Text(fmt.Sprintf("line %d of the panel", i))))
	}
	body := html.Div(append([]ui.Arg{css.Style("overflow-y: auto; flex: 1; min-height: 0")}, lines...)...)
	panel := html.Div(css.Style(style), body)
	d := usual.Document()
	d.Body().Append(panel)
	return d, panel
}

func TestAShrinkToFitBoxTakesItsBodysNewScrollbarInAtOnce(t *testing.T) {
	d, panel := scrollingPanel(shrinkToFit)
	d.Layout(geom.V2(640, 360))
	wide := d.BorderBox(panel).W
	css.SetStyle(panel, shrinkToFit+"; max-height: 120px")
	d.Layout(geom.V2(640, 360))
	assert.InDelta(t, wide+15, d.BorderBox(panel).W, 0.01,
		"held short, it widens by its body's scrollbar in the same layout")

	f, fresh := scrollingPanel(shrinkToFit + "; max-height: 120px")
	f.Layout(geom.V2(640, 360))
	assert.Equal(t, dom.BorderBoxOf(fresh).W, dom.BorderBoxOf(panel).W, "as wide as one laid out short from the start")
}
