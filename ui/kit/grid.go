package kit

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Grid places its children in rows of columns cells, the old ember/ui's Grid: a CSS grid of class
// "kit-grid", each column as wide as its widest cell, 4 points apart, the cells of a row on
// one baseline, so a label lines up with its value. Columns gives other tracks, so a column can take the room left.
func Grid(columns int, args ...ui.Arg) *ui.Node {
	widest := style.TrackOf(style.MaxContent)
	tracks := style.Repeat(max(columns, 1), widest)

	grid := ui.Div(
		ui.Class("kit-grid"),
		ui.Styled(style.GridTemplateColumns(tracks)),
	)
	for _, arg := range args {
		arg.Apply(grid)
	}

	return grid
}

// Columns sets a grid's column tracks as CSS writes them, such as "max-content 1fr". It
// adds to the style attribute, so it goes after a css.Style.
func Columns(tracks string) ui.Arg {
	return css.Style("grid-template-columns: " + tracks)
}
