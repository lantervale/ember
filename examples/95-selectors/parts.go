package main

import "github.com/lantervale/ember/ui/selector"

// part is a pseudo-element: a selector's last word, naming a part of the
// elements it picks. It has no elements of the page to match.
type part interface {
	String() string
	Specificity() selector.Specificity
}

// parts is the parts of an element a selector can end with: the boxes made
// for ::before and ::after, the text a user selects, the room a field's
// placeholder takes, a scrollbar and its thumb.
func parts() []part {
	item := selector.Class("item")

	return []part{
		item.Before(),
		item.After(),
		item.Marker(),
		item.Selection(),
		selector.Tag("input").Placeholder(),
		selector.Tag("dialog").Backdrop(),
		selector.Any().Scrollbar(selector.Vertical),
		selector.Any().ScrollbarThumb(selector.Hovered),
	}
}
