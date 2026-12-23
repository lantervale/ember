package main

import "github.com/lantervale/ember/ui/selector"

// states asks what an element is or does, where it stands among its
// siblings, and what language and direction it is in.
func states() []selector.Selector {
	item := selector.Class("item")

	return []selector.Selector{
		item.Disabled(),
		selector.Any().Checked(),
		item.Hover(),
		item.FirstChild(),
		item.NthChild(2, 1),
		item.NthChild(0, 2),
		item.Not(selector.Any().Disabled()).LastOfType(),
		selector.Tag("li").Lang("fr"),
	}
}
