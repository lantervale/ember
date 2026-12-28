// Package uses asks nodes where they are, with a page at hand in each way a file has one.
package uses

import "github.com/lantervale/ember/ui"

type screen struct {
	doc  *ui.Document
	card *ui.Node
}

type crate struct{}

func (crate) Box() int { return 1 }

func given(page *ui.Document, item *ui.Node) int {
	return item.Box() + item.Children()[item.Box()].Box() // both
}

func (s *screen) held() int {
	return s.card.Box()
}

func made() int {
	page := &ui.Document{}
	item := &ui.Node{}

	return item.Box() + crate{}.Box() + size(page)
}

func size(page *ui.Document) int { return 0 }

func inside(item *ui.Node) int {
	at := item.Box()
	page := &ui.Document{}

	return at + func() int { return item.Box() }() + size(page)
}

func several(one, other *ui.Document, item *ui.Node) int { return item.Box() }

func none(item *ui.Node) int { return item.Box() }

func asAValue(page *ui.Document, item *ui.Node) func() int { return item.Box }
