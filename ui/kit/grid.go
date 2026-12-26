package kit

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Grid places its children in rows of columns cells, the old ember/ui's Grid: a CSS grid of class
// "kit-grid", each column as wide as its widest cell, 4 points apart, the cells of a row on
// one baseline, so a label lines up with its value. Columns gives other tracks, so a column can take the room left.
func Grid(columns int, args ...ui.Arg) *ui.Node {
	widest := style.TrackOf(style.MaxContent)
	tracks := style.Repeat(max(columns, 1), widest)

	grid := html.Div(
		ui.Class("kit-grid"),
		ui.Styled(style.GridTemplateColumns(tracks)),
	)
	for _, arg := range args {
		arg.Apply(grid)
	}

	return grid
}

// Columns sets a grid's column tracks: style.Fr(1) for a share of the room left,
// style.TrackOf(style.MaxContent) for the width of the widest cell.
func Columns(tracks ...style.Track) ui.Arg {
	list := style.Tracks(tracks...)

	return ui.Styled(style.GridTemplateColumns(list))
}
