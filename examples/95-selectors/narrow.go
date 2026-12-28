package main

import "github.com/lantervale/ember/ui/selector"

// narrow asks the elements picked for more: a class beside a tag, an
// attribute, and a selector that holds others (Is, Where, Not, Has).
func narrow() []selector.Selector {
	item := selector.Class("item")
	off := selector.Class("off")
	checkbox := selector.Attr("type").Equals("checkbox")

	return []selector.Selector{
		selector.Tag("li").Class("item"),
		selector.Any().Attr(checkbox),
		item.Is(selector.Tag("li"), selector.Tag("button")),
		item.Where(selector.Tag("button")),
		item.Not(off),
		selector.Tag("ul").Has(selector.Child, off),
	}
}
