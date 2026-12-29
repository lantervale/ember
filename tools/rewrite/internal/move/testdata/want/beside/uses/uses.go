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
	return page.BorderBox(item) + page.BorderBox(item.Children()[page.BorderBox(item)]) // both
}

func (s *screen) held() int {
	return s.doc.BorderBox(s.card)
}

func made() int {
	page := &ui.Document{}
	item := &ui.Node{}

	return page.BorderBox(item) + crate{}.Box() + size(page)
}

func size(page *ui.Document) int { return 0 }

func inside(item *ui.Node) int {
	at := item.Box()
	page := &ui.Document{}

	return at + func() int { return page.BorderBox(item) }() + size(page)
}

func several(one, other *ui.Document, item *ui.Node) int { return item.Box() }

func none(item *ui.Node) int { return item.Box() }

func asAValue(page *ui.Document, item *ui.Node) func() int { return item.Box }
