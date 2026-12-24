package computed

import "github.com/lantervale/ember/geom"

// ViewBoxKind is the function an object-view-box is written with.
type ViewBoxKind uint8

const (
	// ViewBoxNone is object-view-box: none, the whole picture.
	ViewBoxNone ViewBoxKind = iota
	// ViewBoxInset is inset(): the picture less its four sides, Values
	// top, right, bottom and left.
	ViewBoxInset
	// ViewBoxRect is rect(): its edges from the picture's top-left,
	// Values top, right, bottom and left, an Auto edge the picture's own.
	ViewBoxRect
	// ViewBoxXywh is xywh(): Values x, y, a width and a height.
	ViewBoxXywh
)

// ObjectViewBox is object-view-box: the part of a replaced element's picture
// that is its picture, laid out and placed by object-fit in its place.
// The zero ObjectViewBox is none.
type ObjectViewBox struct {
	Kind   ViewBoxKind
	Values [4]Length
	Auto   [4]bool
}

// In is the part of a picture of natural size the view box keeps, in
// the picture's points from its top-left; ok false for none, and for a
// box of no area, which keeps the whole picture as none does.
func (v ObjectViewBox) In(natural geom.Vec2) (geom.Rect, bool) {
	var r geom.Rect
	switch v.Kind {
	case ViewBoxNone:
		return r, false
	case ViewBoxInset:
		top := v.Values[0].At(natural.Y)
		right := v.Values[1].At(natural.X)
		bottom := v.Values[2].At(natural.Y)
		left := v.Values[3].At(natural.X)
		r = geom.Rect{X: left, Y: top, W: natural.X - left - right, H: natural.Y - top - bottom}
	case ViewBoxRect:
		top := v.edge(0, natural.Y, 0)
		right := v.edge(1, natural.X, natural.X)
		bottom := v.edge(2, natural.Y, natural.Y)
		left := v.edge(3, natural.X, 0)
		r = geom.Rect{X: left, Y: top, W: right - left, H: bottom - top}
	case ViewBoxXywh:
		r = geom.Rect{
			X: v.Values[0].At(natural.X),
			Y: v.Values[1].At(natural.Y),
			W: v.Values[2].At(natural.X),
			H: v.Values[3].At(natural.Y),
		}
	}
	if r.W <= 0 || r.H <= 0 {
		return geom.Rect{}, false
	}

	return r, true
}

// edge is rect()'s edge i against extent, or auto where it is auto.
func (v ObjectViewBox) edge(i int, extent, auto float32) float32 {
	if v.Auto[i] {
		return auto
	}

	return v.Values[i].At(extent)
}
