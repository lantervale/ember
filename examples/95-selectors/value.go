package main

import "github.com/lantervale/ember/ui/selector"

// value shows that a selector is a value: each method gives a new selector
// and leaves the one it was called on as it was, so a selector can be kept,
// shared and built on.
func value() []selector.Selector {
	item := selector.Class("item")
	hovered := item.Hover()
	focused := item.Focus()
	both := hovered.Focus()

	return []selector.Selector{
		item,
		hovered,
		focused,
		both,
		item,
	}
}
