package draw

import (
	"unsafe"

	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/render"
)

// state is what a List applies to everything drawn on it as it is drawn:
// a range recorded under one state replays only under the same.
type state struct {
	transform   geom.Transform2D
	transformed bool
	modulate    color.Color
	modulated   bool
	blend       Blend
	snap        bool
	light       LightMode
	left, class uint8
	clip        geom.Rect
	clipped     bool
	round       Rounded
	cut         Cut
}

func (c *List) state() state {
	clip, clipped := c.clip()
	return state{
		c.transform,
		c.transformed,
		c.modulate,
		c.modulated,
		c.blend,
		c.SnapVertices,
		c.light,
		c.left,
		c.class,
		clip,
		clipped,
		c.round(),
		c.cut(),
	}
}

// Mark is a point in a List, and the List's state there, to record what is
// drawn from it.
type Mark struct {
	vertices, indices, batches, refs int
	state                            state
}

// Mark is where the List is now.
func (c *List) Mark() Mark {
	return Mark{len(c.Vertices), len(c.Indices), len(c.Batches), len(c.Refs), c.state()}
}

// Resume puts the List's state back as it was at m, its clips cut back
// to the depth they had there: what a drawing that stopped halfway left
// set. What was drawn since stays.
func (c *List) Resume(m Mark, clips int) {
	s := m.state
	c.transform, c.transformed, c.modulate, c.modulated = s.transform, s.transformed, s.modulate, s.modulated
	c.blend, c.SnapVertices, c.light, c.left, c.class = s.blend, s.snap, s.light, s.left, s.class
	if clips < len(c.clips) {
		c.clips = c.clips[:clips]
	}
}

// Clips is how many clips are pushed.
func (c *List) Clips() int { return len(c.clips) }

// Recording is a range of a List copied to be drawn again, as it was, at
// the same place under the same state: a UI host's last frame, replayed
// when nothing in it changed. A List draws it by reference (Replay): the
// GPU keeps a recording's vertices in buffers of its own, uploaded once
// per Version, so a frame that replays sends nothing of it again
// (decision 0286). It keeps the fonts and textures it drew alive; the
// GPU reads their versions as they are when replayed.
type Recording struct {
	vertices []Vertex
	// indices count from the recording's first vertex; the batches'
	// First from its first index.
	indices []uint32
	batches []Batch
	state   state
	ok      bool
	// version counts the times the recording was written, so the GPU
	// knows when what it holds of it is stale.
	version uint64
}

// Ok reports whether r holds a range Replay can draw.
func (r *Recording) Ok() bool { return r.ok }

// Version counts the times r was recorded or emptied: what the GPU holds
// of r stands while it does not change.
func (r *Recording) Version() uint64 { return r.version }

// Data is what r holds, for the GPU to keep: its vertices, the indices
// into them from 0, and the batches whose First count from the first
// index.
func (r *Recording) Data() ([]Vertex, []uint32, []Batch) { return r.vertices, r.indices, r.batches }

// Room is the memory r holds for what it recorded, in bytes, its spare
// room included.
func (r *Recording) Room() int {
	vertices := cap(r.vertices) * int(unsafe.Sizeof(Vertex{}))
	indices := cap(r.indices) * 4
	batches := cap(r.batches) * int(unsafe.Sizeof(Batch{}))

	return vertices + indices + batches
}

// Forget empties r, keeping its room: it replays nothing.
func (r *Recording) Forget() {
	r.ok = false
	clear(r.batches)
	r.vertices, r.indices, r.batches = r.vertices[:0], r.indices[:0], r.batches[:0]
	r.version++
}

// Record copies what c drew since m into r, reusing r's room, and reports
// whether it can be replayed. It can't when c's state moved from m's, or
// when the range has lit vertices, a masked batch, one cut by a pass's
// picture (drawn only in the frame that made it) or one drawn alone (a
// pass's picture, a render texture): r then replays nothing.
func (c *List) Record(m Mark, r *Recording) bool { return c.RecordPictured(m, r, nil) }

// RecordPictured is Record for a drawing that showed pictures passes drew
// in the same frame: a batch drawn alone, masked or cut by a picture is
// kept when every picture it reads is one of theirs, and each pass's list
// must be one Record would keep, as a replay hands them to the GPU again.
func (c *List) RecordPictured(m Mark, r *Recording, passes []*Pass) bool {
	if c.state() != m.state || !keepablePasses(passes) {
		r.Forget()
		return false
	}
	return c.recordRange(m, c.Mark(), r, passes)
}

// RecordRange copies what c drew from one mark to a later one into r, as
// Record does, under the state at from whatever the state at to: a range
// of a drawing that leaves gaps for ReplayAround to fill. No draw call
// straddles either mark. A recording the range drew by reference is
// copied into r, in its place.
func (c *List) RecordRange(from, to Mark, r *Recording) bool { return c.recordRange(from, to, r, nil) }

// RecordRangePictured is RecordRange for a range that showed pictures passes
// drew in the same frame, as RecordPictured keeps them.
func (c *List) RecordRangePictured(from, to Mark, r *Recording, passes []*Pass) bool {
	if !keepablePasses(passes) {
		r.Forget()
		return false
	}
	return c.recordRange(from, to, r, passes)
}

// SameStates reports whether the List had the same state at a and b.
func SameStates(a, b Mark) bool { return a.state == b.state }

// keepablePasses reports whether each of passes draws a list Record would
// keep whole, reading no picture but theirs.
func keepablePasses(passes []*Pass) bool {
	for _, p := range passes {
		if !lightless(p.List.Vertices) {
			return false
		}
		for i := range p.List.Batches {
			if !keepable(&p.List.Batches[i], passes) {
				return false
			}
		}
	}
	return true
}

// lightless reports whether no vertex of vs is lit by a spread light.
func lightless(vs []Vertex) bool {
	for _, v := range vs {
		if v.LightSpread != (geom.Vec2{}) {
			return false
		}
	}
	return true
}

// keepable reports whether b can be drawn again from a recording: a batch
// that reads no picture, or only those the passes drew.
func keepable(b *Batch, passes []*Pass) bool {
	if b.Mask != nil && !drawnBy(b.Mask, passes) {
		return false
	}
	if b.Cut.Mask != nil && b.Cut.Mask.Image == nil && !drawnBy(b.Cut.Mask, passes) {
		return false
	}
	if !b.alone {
		return true
	}
	for _, image := range b.Images[:b.ImageCount] {
		if !drawnBy(image, passes) {
			return false
		}
	}
	return true
}

// drawnBy reports whether t is the target of one of passes.
func drawnBy(t *render.Texture, passes []*Pass) bool {
	return slices.ContainsFunc(passes, func(p *Pass) bool { return p.Target == t })
}

func (c *List) recordRange(from, to Mark, r *Recording, passes []*Pass) bool {
	r.Forget()
	if !lightless(c.Vertices[from.vertices:to.vertices]) {
		return false
	}
	r.vertices = append(r.vertices, c.Vertices[from.vertices:to.vertices]...)
	own := vertexIndex(from.vertices)
	ref := from.refs
	first := max(from.batches-1, 0)
	for n := first; n < to.batches; n++ {
		for ref < to.refs && c.Refs[ref].Batch <= n {
			if !r.take(c.Refs[ref].Rec, c.Refs[ref].Placement) {
				return false
			}
			ref++
		}
		b := c.Batches[n]
		start, end := max(b.First, from.indices), min(b.First+b.Count, to.indices)
		if end <= start {
			continue
		}
		if !keepable(&b, passes) {
			return false
		}
		b.First, b.Count = len(r.indices), end-start
		for _, i := range c.Indices[start:end] {
			r.indices = append(r.indices, i-own)
		}
		r.batches = append(r.batches, b)
	}
	for ; ref < to.refs; ref++ {
		if !r.take(c.Refs[ref].Rec, c.Refs[ref].Placement) {
			return false
		}
	}
	r.state, r.ok = from.state, true
	return true
}

// take copies k, placed by p, into r after what r holds, and reports
// whether it could: not when k holds nothing.
func (r *Recording) take(k *Recording, p Placement) bool {
	if !k.ok {
		return false
	}
	base, at := vertexIndex(len(r.vertices)), len(r.indices)
	for _, v := range k.vertices {
		r.vertices = append(r.vertices, p.vertex(v))
	}
	for _, i := range k.indices {
		r.indices = append(r.indices, i+base)
	}
	for _, b := range k.batches {
		b = p.Place(b)
		b.First += at
		r.batches = append(r.batches, b)
	}
	return true
}

// Replay draws r again at the end of c, by reference: the GPU draws it
// from the buffers it keeps of r, in its place among c's batches. It
// draws nothing, reporting false, when r holds nothing replayable or c's
// state is not the one r was recorded under.
func (c *List) Replay(r *Recording) bool { return c.ReplayAt(r, Placement{}) }

// ReplayAt is Replay with r drawn under p: moved and cut by the GPU as
// it draws, nothing of r touched.
func (c *List) ReplayAt(r *Recording, p Placement) bool {
	if !r.ok || c.state() != r.state {
		return false
	}
	c.refer(r, p)
	return true
}

// ReplayAround replays parts in turn, the ranges of one drawing recorded
// around its gaps, calling fill with a gap's number between two, and
// reports whether it did: not when a part holds nothing replayable or c's
// state is not the one the first part was recorded under. A fill leaves
// c's state as it found it; where one does not, what the replay drew is
// taken back.
func (c *List) ReplayAround(parts []Recording, fill func(gap int)) bool {
	return c.ReplayAroundAt(parts, Placement{}, fill)
}

// ReplayAroundAt is ReplayAround with the parts drawn under p, the fills
// where they are drawn.
func (c *List) ReplayAroundAt(parts []Recording, p Placement, fill func(gap int)) bool {
	for i := range parts {
		if !parts[i].ok {
			return false
		}
	}

	return c.Around(len(parts), func(i int) bool {
		if i == 0 {
			return c.ReplayAt(&parts[0], p)
		}
		return c.Refer(&parts[i], p)
	}, fill)
}

// Refer is ReplayAt with no check of c's state: for the later parts of a
// drawing replayed around its gaps, recorded under whatever state the
// gaps left, which draw as recorded, their batches carrying their clips.
func (c *List) Refer(r *Recording, p Placement) bool {
	if !r.ok {
		return false
	}
	c.refer(r, p)
	return true
}

// Around draws n parts of one drawing in turn, part drawing each and
// reporting whether it could, and fill drawing gap i between parts i
// and i+1, and reports whether all were drawn. A fill leaves c's state as
// it found it; where one does not, or a part is not drawn, what was drawn
// since the first part is taken back.
func (c *List) Around(n int, part func(i int) bool, fill func(gap int)) bool {
	if n == 0 {
		return false
	}
	start := c.Mark()
	var open Batch
	if start.batches > 0 {
		open = c.Batches[start.batches-1]
	}
	rewind := func() bool {
		c.Truncate(start)
		if start.batches > 0 {
			c.Batches[start.batches-1] = open
		}
		return false
	}
	for i := range n {
		if i > 0 {
			fill(i - 1)
			if !c.SameState(start) {
				return rewind()
			}
		}
		if !part(i) {
			return rewind()
		}
	}

	return true
}

// SameState reports whether c's state is the one it had at m.
func (c *List) SameState(m Mark) bool { return c.state() == m.state }

// Glyphs reports whether r draws text: a batch of it has a font's atlas.
func (r *Recording) Glyphs() bool {
	for _, b := range r.batches {
		if b.Atlas != nil {
			return true
		}
	}
	return false
}
