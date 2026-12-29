package ui

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// sortHeaders are grid's titles that sort and show, in tree order.
func sortHeaders(grid *Node) []*Node {
	var out []*Node
	dom.Walk(grid, func(n *Node) bool {
		if n.IsText() || n != grid && isGrid(n) {
			return false
		}
		if isSortHeader(n) && hasWidth(n) {
			out = append(out, n)
		}

		return true
	})

	return out
}

// focusTitles moves the focus from grid's rows up to its titles: to the one the rows are sorted
// by, else the first. It reports whether one sorts.
func (d *Document) focusTitles(grid *Node) bool {
	titles := sortHeaders(grid)
	if len(titles) == 0 {
		return false
	}

	to := titles[0]
	for _, title := range titles {
		if order, _ := title.Attr("aria-sort"); order != "none" {
			to = title
			break
		}
	}

	return d.moveFocus(func() bool { return d.focus.Set(to, true) })
}

// mirrored is i in what runs from right to left: Left for Right, and Right for Left.
func mirrored(i control.Intent) control.Intent {
	if i == control.Left {
		return control.Right
	}
	if i == control.Right {
		return control.Left
	}

	return i
}

// titleIntent answers i for the focused title n of a grid, as WAI-ARIA's grid pattern: Left and
// Right move along the titles that sort as they show, Home and End to the first and the last, Down back to the
// rows, and an activation sorts by it.
func (d *Document) titleIntent(n *Node, i control.Intent) bool {
	grid := gridOf(n)
	titles := sortHeaders(grid)
	at := slices.Index(titles, n)
	if at < 0 {
		return false
	}
	if b := d.tree.Of[grid]; b != nil && b.Style != nil && b.Style.Dir == computed.RTL {
		i = mirrored(i)
	}

	to := n
	switch i {
	case control.Activate:
		return d.gridClick(n)
	case control.Down:
		to = grid
	case control.Left:
		to = titles[max(at-1, 0)]
	case control.Right:
		to = titles[min(at+1, len(titles)-1)]
	case control.Home:
		to = titles[0]
	case control.End:
		to = titles[len(titles)-1]
	case control.Up:
		// nothing of the grid lies over its titles
	case control.None, control.Back, control.PageUp, control.PageDown:
		return false
	}
	d.moveFocus(func() bool { return d.focus.Set(to, true) })

	return true
}
