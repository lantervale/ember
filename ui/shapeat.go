package ui

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/paint"
)

// pointedPicture is a picture of shapes that tells them apart for a pointer: ui/svg's.
type pointedPicture interface {
	PlaceAt(at, size geom.Vec2) (int, bool)
}

// shapeAt is the shape under at, in the space of the tree of boxes, that n draws, the element found
// there with the box hit; n itself where it is no svg with elements in it, or shows none there.
func (d *Document) shapeAt(hit *box.Box, n *Node, at geom.Vec2, opts ...paint.Option) *Node {
	if n == nil || hit == nil || hit.Node != n || dom.TagOf(n) != dom.Svg || dom.ChildCount(n) == 0 {
		return n
	}
	url, shows := dom.Picture(n)
	if !shows {
		return n
	}
	d.image(url)
	drawn, read := d.vectors[url]
	if !read {
		return n
	}
	picture, tells := drawn.pic.(pointedPicture)
	if !tells {
		return n
	}

	within, _ := paint.HitWithin(d.inked(), at, opts...)
	edges := hit.Border.Left + hit.Border.Right + hit.Padding.Left + hit.Padding.Right
	ends := hit.Border.Top + hit.Border.Bottom + hit.Padding.Top + hit.Padding.Bottom
	place, found := picture.PlaceAt(within, geom.V2(hit.Size.X-edges, hit.Size.Y-ends))
	if !found {
		return n
	}
	if shape := dom.Drew(n, place); shape != nil {
		return shape
	}

	return n
}
