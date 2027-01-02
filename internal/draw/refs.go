package draw

import (
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
)

// Ref is a recording a List draws by reference: Rec, drawn before the
// List's batch number Batch, by the GPU from the buffers it keeps of Rec
// (decision 0286). A List's Refs are in the order they were drawn.
type Ref struct {
	Rec       *Recording
	Placement Placement
	// Batch is how many of the List's own batches are drawn before Rec,
	// Vertices and Indices how many of its vertices and indices were
	// drawn by then.
	Batch, Vertices, Indices int
}

// refer draws r by reference, and seals the open batch: what is drawn
// next starts a batch of its own, after r.
func (c *List) refer(r *Recording, p Placement) {
	ref := Ref{Rec: r, Placement: p, Batch: len(c.Batches), Vertices: len(c.Vertices), Indices: len(c.Indices)}
	c.Refs = append(c.Refs, ref)
	c.sealed = len(c.Batches)
}

// Truncate takes back what c drew since m, its references included. The
// state is left as it is.
func (c *List) Truncate(m Mark) {
	c.version++
	clear(c.Batches[m.batches:])
	c.Vertices, c.Indices, c.Batches = c.Vertices[:m.vertices], c.Indices[:m.indices], c.Batches[:m.batches]
	clear(c.Refs[m.refs:])
	c.Refs = c.Refs[:m.refs]
	if n := len(c.Batches); n > 0 {
		b := &c.Batches[n-1]
		if b.First+b.Count > m.indices {
			b.Count = m.indices - b.First
		}
	}
	c.sealed = 0
	if n := len(c.Refs); n > 0 {
		c.sealed = c.Refs[n-1].Batch
	}
}

// Inline copies every recording c refers to into c itself, in its place,
// as a replay once copied it: for what reads or moves the vertices (Shift,
// Extent, a test comparing two drawings). The drawing is the same; a
// recording's first batch joins the open batch where drawing it would
// have.
func (c *List) Inline() {
	if len(c.Refs) == 0 {
		return
	}
	var flat List
	flat.Vertices = slices.Grow(flat.Vertices, len(c.Vertices))
	flat.Indices = slices.Grow(flat.Indices, len(c.Indices))
	flat.Batches = slices.Grow(flat.Batches, len(c.Batches))
	v, i, b := 0, 0, 0
	for _, ref := range c.Refs {
		flat.copyOwn(c, v, ref.Vertices, i, ref.Indices, b, ref.Batch)
		v, i, b = ref.Vertices, ref.Indices, ref.Batch
		flat.copyRecording(ref.Rec, ref.Placement)
	}
	flat.copyOwn(c, v, len(c.Vertices), i, len(c.Indices), b, len(c.Batches))
	clear(c.Refs)
	c.Vertices, c.Indices, c.Batches, c.Refs = flat.Vertices, flat.Indices, flat.Batches, c.Refs[:0]
	c.sealed = 0
}

// Flat is a copy of c with every recording it refers to copied in, in its
// place (Inline), sharing nothing with c, which is left as it is: for
// what reads a frame's vertices as a whole paint would have drawn them.
func (c *List) Flat() *List {
	flat := List{
		Vertices: slices.Clone(c.Vertices),
		Indices:  slices.Clone(c.Indices),
		Batches:  slices.Clone(c.Batches),
		Refs:     slices.Clone(c.Refs),
	}
	flat.Inline()

	return &flat
}

// copyOwn appends from's own vertices, indices and batches in the given
// ranges, moved by what c holds already.
func (c *List) copyOwn(from *List, v0, v1, i0, i1, b0, b1 int) {
	shift := vertexIndex(len(c.Vertices)) - vertexIndex(v0)
	at := len(c.Indices) - i0
	c.Vertices = append(c.Vertices, from.Vertices[v0:v1]...)
	for _, i := range from.Indices[i0:i1] {
		c.Indices = append(c.Indices, i+shift)
	}
	for k, b := range from.Batches[b0:b1] {
		b.First += at
		if k == 0 && c.merges(b) {
			c.extend(b)
			continue
		}
		c.Batches = append(c.Batches, b)
	}
}

// extend has c's open batch take b, which merges allowed.
func (c *List) extend(b Batch) {
	open := &c.Batches[len(c.Batches)-1]
	if open.Atlas == nil {
		open.Atlas = b.Atlas
	}
	if open.ImageCount == 0 {
		open.Images, open.ImageCount = b.Images, b.ImageCount
	}
	if b.Lit {
		open.Lit = true
	}
	if b.Repeating {
		open.Repeating = true
	}
	if !b.Solid {
		open.Solid = false
	}
	open.Count += b.Count
}

// copyRecording appends r's drawing placed by p, its first batch merged
// into c's open one where drawing it would have.
func (c *List) copyRecording(r *Recording, p Placement) {
	base, at := vertexIndex(len(c.Vertices)), len(c.Indices)
	for _, v := range r.vertices {
		c.Vertices = append(c.Vertices, p.vertex(v))
	}
	for _, i := range r.indices {
		c.Indices = append(c.Indices, i+base)
	}
	for k, b := range r.batches {
		b = p.Place(b)
		b.First += at
		if k == 0 && c.merges(b) {
			c.extend(b)
			continue
		}
		c.Batches = append(c.Batches, b)
	}
}

// merges reports whether b can extend c's open batch: drawn right after
// it, with a font it can take, the same images in the same slots (or
// either without any), the same blend, clip and mask, and both of
// gradients or neither.
func (c *List) merges(b Batch) bool {
	n := len(c.Batches)
	if n == 0 {
		return false
	}
	open := c.Batches[n-1]
	images := open.ImageCount == 0 || b.ImageCount == 0 ||
		open.ImageCount == b.ImageCount && slices.Equal(open.Images[:open.ImageCount], b.Images[:b.ImageCount])
	return !open.alone && open.Mask == nil && open.First+open.Count == b.First &&
		(open.Atlas == nil || b.Atlas == nil || open.Atlas == b.Atlas) && images &&
		open.Blend == b.Blend && open.Clipped == b.Clipped && open.Clip == b.Clip && open.Round == b.Round &&
		open.Cut == b.Cut && open.Gradient == b.Gradient
}

// triangle is one triangle as the GPU draws it: its three vertices and
// the batch they are drawn with, but where the batch lies and how it is
// shared: the one picture or atlas the triangle reads, in slot 0. image is that picture, for a pass's too,
// which b has as any pass's (anyPass).
type triangle struct {
	v     [3]Vertex
	b     Batch
	image *render.Texture
}

// triangles are what c drew from one mark to a later one, in drawing
// order, the recordings it referred to included.
func (c *List) triangles(from, to Mark) []triangle {
	var out []triangle
	ref := from.refs
	first := max(from.batches-1, 0)
	for n := first; n < to.batches; n++ {
		for ref < to.refs && c.Refs[ref].Batch <= n {
			out = c.Refs[ref].Rec.triangles(out, c.Refs[ref].Placement)
			ref++
		}
		b := c.Batches[n]
		start, end := max(b.First, from.indices), min(b.First+b.Count, to.indices)
		for i := start; i+3 <= end; i += 3 {
			out = append(out, trianglesOf(c.Vertices, c.Indices[i:i+3], b))
		}
	}
	for ; ref < to.refs; ref++ {
		out = c.Refs[ref].Rec.triangles(out, c.Refs[ref].Placement)
	}
	return out
}

// triangles appends r's triangles, placed by p, to out.
func (r *Recording) triangles(out []triangle, p Placement) []triangle {
	for _, b := range r.batches {
		for i := b.First; i+3 <= b.First+b.Count; i += 3 {
			t := trianglesOf(r.vertices, r.indices[i:i+3], p.Place(b))
			for k := range t.v {
				t.v[k] = p.vertex(t.v[k])
			}
			out = append(out, t)
		}
	}
	return out
}

func trianglesOf(vs []Vertex, is []uint32, b Batch) triangle {
	t := triangle{v: [3]Vertex{vs[is[0]], vs[is[1]], vs[is[2]]}}
	kind, slot := Kind(t.v[0].Shape.X), Slot(t.v[0].Shape.X)
	for i := range t.v {
		t.v[i].Shape.X = float32(Kind(t.v[i].Shape.X))
	}
	b.First, b.Count, b.Solid = 0, 0, false
	if kind != KindText {
		b.Atlas = nil
	}
	t.image = b.Images[slot]
	b.Images, b.ImageCount = [MaxImages]*render.Texture{}, 0
	if kind == KindImage || kind == KindSmoothImage || kind == KindRegionImage {
		b.Images[0], b.ImageCount = anyPass(t.image), 1
	}
	b.Mask = anyPass(b.Mask)
	b.Cut.Mask = anyPass(b.Cut.Mask)
	t.b = b

	return t
}

// pass stands for any pass's picture in a compared triangle: two
// drawings of the same frame each draw their pictures into passes of their
// own, so a pass's texture is told from a picture of pixels, never from
// another pass's.
//
//nolint:gochecknoglobals // a sentinel, never drawn
var pass = &render.Texture{}

// anyPass is t, or pass when t is a pass's target.
func anyPass(t *render.Texture) *render.Texture {
	if t != nil && t.Image == nil {
		return pass
	}

	return t
}

// SameDrawing reports whether what c drew from a to b is what it drew
// from b to end, triangle for triangle, each with the batch it is drawn
// in, the vertices within points of each other: a replay held to a whole
// drawing of the same, placed on a translation rounded as a float is. The
// first difference is described.
func (c *List) SameDrawing(a, b, end Mark, within float32) (string, bool) {
	return sameTriangles(c.triangles(a, b), c.triangles(b, end), within)
}

// SameDrawingInside is SameDrawing of what shows inside: the triangles
// touching it alone, each cut to it. A frame drawn a screen ahead of its
// viewport and placed, against a whole drawing a screen ahead of the same
// viewport: the two reach different lengths past it, under clips of
// different reaches, and show the same in it. passes are those of the two, looked into (through).
func (c *List) SameDrawingInside(a, b, end Mark, within float32, inside geom.Rect, passes []*Pass) (string, bool) {
	shown := func(from, to Mark) []triangle {
		return cutTo(through(c.triangles(from, to), passes, inside, within), inside, within)
	}
	got, want := shown(a, b), shown(b, end)

	return sameTriangles(got, want, within)
}

// cutTo keeps the triangles of ts whose bounds come within tol of r, so
// that one on its edge is kept whichever way it rounds, each clipped to r
// and its vertices brought into r: a solid drawn past r on one side and
// further on the other shows the same in r. What a vertex carries besides
// its position stays, so a shade or a picture reaching differently past r
// still differs.
func cutTo(ts []triangle, r geom.Rect, tol float32) []triangle {
	near := geom.Rect{X: r.X - tol, Y: r.Y - tol, W: r.W + 2*tol, H: r.H + 2*tol}
	out := ts[:0]
	for _, t := range ts {
		if !t.touches(near) {
			continue
		}
		if t.b.Clipped {
			t.b.Clip = intersect(t.b.Clip, r)
		} else {
			t.b.Clip, t.b.Clipped = r, true
		}
		if t.hidden(tol) {
			// asked before its corners are brought into r, which leaves one that touches r a
			// hairline
			continue
		}
		for i := range t.v {
			t.v[i].Pos.X = min(max(t.v[i].Pos.X, r.X), r.X+r.W)
			t.v[i].Pos.Y = min(max(t.v[i].Pos.Y, r.Y), r.Y+r.H)
		}
		out = append(out, t)
	}
	return out
}

// touches reports whether t's bounds meet r.
func (t triangle) touches(r geom.Rect) bool {
	b := t.bounds()

	return b.X+b.W >= r.X && b.X <= r.X+r.W && b.Y+b.H >= r.Y && b.Y <= r.Y+r.H
}

func (t triangle) bounds() geom.Rect {
	lo, hi := t.v[0].Pos, t.v[0].Pos
	for _, v := range t.v[1:] {
		lo = geom.V2(min(lo.X, v.Pos.X), min(lo.Y, v.Pos.Y))
		hi = geom.V2(max(hi.X, v.Pos.X), max(hi.Y, v.Pos.Y))
	}

	return geom.Rect{X: lo.X, Y: lo.Y, W: hi.X - lo.X, H: hi.Y - lo.Y}
}

// showing keeps the triangles of ts that are not hidden.
func showing(ts []triangle, tol float32) []triangle {
	return slices.DeleteFunc(ts, func(t triangle) bool { return t.hidden(tol) })
}

// hidden reports whether t's clip leaves no more than tol of it: it shows nothing, as a line of text
// that ends at the edge of its clip, and a paint may draw it or not. A hairline that no clip cuts is
// thin by itself, and shows.
func (t triangle) hidden(tol float32) bool {
	if !t.b.Clipped {
		return false
	}
	own := t.bounds()
	seen := intersect(own, t.b.Clip)
	lost := func(seen, own float32) bool { return seen <= tol && (seen < own || own == 0) }

	return lost(seen.W, own.W) || lost(seen.H, own.H)
}

// sameTriangles holds got to want, each within points of the other, as far as they show.
func sameTriangles(got, want []triangle, within float32) (string, bool) {
	got, want = showing(got, within), showing(want, within)
	if len(got) != len(want) {
		for i := range min(len(got), len(want)) {
			if !got[i].within(want[i], within) {
				return fmt.Sprintf("%d triangles, a whole drawing has %d; the first apart, %d: %+v, a whole drawing has %+v",
					len(got), len(want), i, got[i], want[i]), false
			}
		}
		more, side := want, "a whole drawing"
		if len(got) > len(want) {
			more, side = got, "the replay"
		}
		return fmt.Sprintf("%d triangles, a whole drawing has %d; %s goes on with %+v",
			len(got), len(want), side, more[min(len(got), len(want))]), false
	}
	for i := range got {
		if !got[i].within(want[i], within) {
			return fmt.Sprintf("triangle %d of %d: %+v, a whole drawing has %+v", i, len(got), got[i], want[i]), false
		}
	}
	return "", true
}

// within reports whether t is o, its vertices and what a placement moves
// in its batch (Place) at most tol points from o's, the rest the same. A
// shape measured in pixels (its field and half-size, Shape.Y, Z and W and
// the UV) rounds as its position does under a scale, so those are held
// within tol too; a picture's texels are read exactly. A colour worked out along an edge, as at the
// corner of a shaded border, rounds with the edge's place.
func (t triangle) within(o triangle, tol float32) bool {
	for i := range t.v {
		a, b := t.v[i], o.v[i]
		if !closeTo(a.Pos, b.Pos, tol) || !sameColor(a.Color, b.Color) {
			return false
		}
		a.Pos, a.Color = b.Pos, b.Color
		if measured(a) {
			if !closeTo(a.UV, b.UV, tol) || !closeTo(geom.V2(a.Shape.Y, a.Shape.Z), geom.V2(b.Shape.Y, b.Shape.Z), tol) ||
				math.Abs(float64(a.Shape.W-b.Shape.W)) > float64(tol) {
				return false
			}
			a.UV, a.Shape.Y, a.Shape.Z, a.Shape.W = b.UV, b.Shape.Y, b.Shape.Z, b.Shape.W
		}
		if a != b {
			return false
		}
	}

	if t.uncut() && o.uncut() {
		t.b.Clip = o.b.Clip
	}

	return t.b.within(o.b, tol)
}

// uncut reports whether t's clip takes nothing off it. A box that moves with its clips, as none
// of them cuts it, shows the same as one drawn again under clips that stay.
func (t triangle) uncut() bool {
	return t.b.Clipped && intersect(t.bounds(), t.b.Clip) == t.bounds()
}

// sameColor reports whether no channel of a and b is apart by more than a hundredth of what a
// screen tells apart.
func sameColor(a, b color.Color) bool {
	const apart = 1.0 / 255 / 100
	near := func(m, n float32) bool { return math.Abs(float64(m-n)) <= apart }

	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B) && near(a.A, b.A)
}

// measured reports whether v's UV and shape are measures in pixels, a
// field drawn by the shader, rather than the texels of a picture.
func measured(v Vertex) bool {
	switch Kind(v.Shape.X) {
	case KindText, KindImage, KindSmoothImage, KindRegionImage:
		return false
	}

	return true
}

// within reports whether b is o, the clips and origins a placement moves
// at most tol points from o's, the clips' sizes too, which round as their
// place does under a scale, the rest the same.
func (b Batch) within(o Batch, tol float32) bool {
	near := closeRect(b.Clip, o.Clip, tol) &&
		sameRound(b.Round, o.Round, tol) &&
		sameCut(b.Cut, o.Cut, tol) &&
		closeTo(b.ToBackdrop.Origin, o.ToBackdrop.Origin, tol)
	if !near {
		return false
	}
	b.Clip = o.Clip
	b.Round = o.Round
	b.Cut = o.Cut
	b.ToBackdrop.Origin = o.ToBackdrop.Origin

	return b == o
}

// sameCut reports whether a and b cut the same, the corners of their masks at most tol apart on
// the surface.
func sameCut(a, b Cut, tol float32) bool {
	if a.Mask == nil || b.Mask == nil {
		return a == b
	}
	if a.Inverted != b.Inverted || !sameMask(a.Mask, b.Mask) {
		return false
	}

	fromA, fromB := a.ToMask.Inverse(), b.ToMask.Inverse()
	for _, corner := range cornersOf(geom.Rect{W: 1, H: 1}) {
		if !closeTo(fromA.Xform(corner), fromB.Xform(corner), tol) {
			return false
		}
	}

	return true
}

// sameMask reports whether a and b cut the same: one mask, or two of the same pixels, each a
// step apart at most, as one made again for another place on the surface rounds.
func sameMask(a, b *render.Texture) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	p, ofP := maskPixels(a)
	q, ofQ := maskPixels(b)
	near := func(m, n uint8) bool { return max(m, n)-min(m, n) <= 1 }

	return len(p) > 0 && ofP == ofQ && slices.EqualFunc(p, q, near)
}

// maskPixels are the pixels of a mask and its size, none for one of another kind than ui makes and a
// program draws: an alpha alone, or a picture.
func maskPixels(mask *render.Texture) ([]uint8, image.Rectangle) {
	switch picture := mask.Image.(type) {
	case *image.Alpha:
		return picture.Pix, picture.Rect
	case *image.RGBA:
		return picture.Pix, picture.Rect
	}

	return nil, image.Rectangle{}
}

// sameRound reports whether a and b cut the same rounded rect, at most
// tol apart on the surface. One in its own space is held by its corners
// there: a placed frame and a whole paint describe one clip from spaces
// apart by the scroll between them.
func sameRound(a, b Rounded, tol float32) bool {
	if a.Radii != b.Radii || a.Local() != b.Local() {
		return false
	}
	if !a.Local() {
		return closeRect(a.Rect, b.Rect, tol)
	}
	if math.Abs(float64(a.Scale-b.Scale)) > float64(tol) {
		return false
	}
	fromA, fromB := a.ToLocal.Inverse(), b.ToLocal.Inverse()
	ofA, ofB := cornersOf(a.Rect), cornersOf(b.Rect)
	for i := range ofA {
		if !closeTo(fromA.Xform(ofA[i]), fromB.Xform(ofB[i]), tol) {
			return false
		}
	}

	return true
}

// cornersOf is r's four corners, from the top left round.
func cornersOf(r geom.Rect) [4]geom.Vec2 {
	return [4]geom.Vec2{
		geom.V2(r.X, r.Y),
		geom.V2(r.X+r.W, r.Y),
		geom.V2(r.X+r.W, r.Y+r.H),
		geom.V2(r.X, r.Y+r.H),
	}
}

// closeRect reports whether a and b are at most tol apart in place and
// in size.
func closeRect(a, b geom.Rect, tol float32) bool {
	return closeTo(geom.V2(a.X, a.Y), geom.V2(b.X, b.Y), tol) && closeTo(geom.V2(a.W, a.H), geom.V2(b.W, b.H), tol)
}

// closeTo reports whether a and b are at most tol apart on each axis.
func closeTo(a, b geom.Vec2, tol float32) bool {
	return math.Abs(float64(a.X-b.X)) <= float64(tol) && math.Abs(float64(a.Y-b.Y)) <= float64(tol)
}
