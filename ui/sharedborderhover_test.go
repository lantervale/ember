package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/ui"
)

// TestASharedBorderIsDrawnInTheColourOfAHover points at a cell of a table whose borders collapse,
// and away again.
func TestASharedBorderIsDrawnInTheColourOfAHover(t *testing.T) {
	cell := html.Td(ui.Text("c"))
	table := html.Table(html.Tbody(html.Tr(html.Td(ui.Text("a")), cell, html.Td(ui.Text("b")))))
	l := liveDocWith(t, []ui.DocumentOption{css.CSS(`
		table { border-collapse: collapse; }
		td { border: 8px solid #008000; padding: 20px; }
		td:hover { border-color: #ff00ff; }
	`)}, table)
	hovered := color.Hex("#ff00ff")
	isDrawn := func() bool {
		l.frames(3)
		for _, v := range draw.FrontFor(l.w, l.win).Flat().Vertices {
			if v.Color == hovered {
				return true
			}
		}

		return false
	}
	assert.False(t, isDrawn(), "before")

	l.win.Input().SetMouse(l.doc.BorderBox(cell).Center())
	assert.True(t, isDrawn(), "while the pointer is on the cell")

	l.win.Input().SetMouse(geom.V2(600, 300))
	assert.False(t, isDrawn(), "once it left")
}
