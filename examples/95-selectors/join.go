package main

import "github.com/lantervale/ember/ui/selector"

// join relates one element to another: its child, any descendant, the
// element right after it, or any after it.
func join() []selector.Selector {
	menu := selector.ID("menu")
	torch := selector.Class("off")
	item := selector.Class("item")

	return []selector.Selector{
		menu.Child(item),
		menu.Descendant(item),
		torch.Next(item),
		torch.Later(selector.Tag("button")),
	}
}
