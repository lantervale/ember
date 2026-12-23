package main

import "github.com/lantervale/ember/ui/selector"

// begin is the four ways to start a selector: every element, a tag, a class,
// an id.
func begin() []selector.Selector {
	return []selector.Selector{
		selector.Any(),
		selector.Tag("li"),
		selector.Class("item"),
		selector.ID("menu"),
	}
}
