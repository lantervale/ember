package draw

import (
	"fmt"
	"slices"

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
// shared: the one picture or atlas the triangle reads, in slot 0.
type triangle struct {
	v [3]Vertex
	b Batch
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
	b.First, b.Count = 0, 0
	if kind != KindText {
		b.Atlas = nil
	}
	image := anyPass(b.Images[slot])
	b.Images, b.ImageCount = [MaxImages]*render.Texture{}, 0
	if kind == KindImage || kind == KindSmoothImage || kind == KindRegionImage {
		b.Images[0], b.ImageCount = image, 1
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
// in: a replay held to a whole drawing of the same. The first difference
// is described.
func (c *List) SameDrawing(a, b, end Mark) (string, bool) {
	got, want := c.triangles(a, b), c.triangles(b, end)
	if len(got) != len(want) {
		return fmt.Sprintf("%d triangles, a whole drawing has %d", len(got), len(want)), false
	}
	for i := range got {
		if got[i] != want[i] {
			return fmt.Sprintf("triangle %d of %d: %+v, a whole drawing has %+v", i, len(got), got[i], want[i]), false
		}
	}
	return "", true
}
