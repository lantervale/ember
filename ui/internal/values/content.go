package values

import "github.com/lantervale/ember/ui/internal/computed"

// ContentPartKind is what a part of content is before the element is known.
type ContentPartKind uint8

const (
	// ContentSaid is a part that is its own computed one: a string, a quote,
	// a counter.
	ContentSaid ContentPartKind = iota
	// ContentAttribute is attr(), the text of the element's attribute.
	ContentAttribute
	// ContentPicture is an image, its address joined to its sheet's.
	ContentPicture
)

// ContentPart is one part of content as declared.
type ContentPart struct {
	Kind      ContentPartKind
	Said      computed.ContentItem
	Attribute string
	Picture   Image
}

// Content is content as declared: normal, none, or its parts in their order.
// The text after a / stands for them where they can't be shown, and is left
// out.
type Content struct {
	Kind  computed.ContentKind
	Parts []ContentPart
}

// Counter is one counter of a counter property as declared: its name and its
// number, or the math function its number is.
type Counter struct {
	Name  string
	Value int
	Maths *Dim
}
