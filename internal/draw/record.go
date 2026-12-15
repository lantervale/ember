package draw

import (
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
	vertices, indices, batches int
	state                      state
}

// Mark is where the List is now.
func (c *List) Mark() Mark {
	return Mark{len(c.Vertices), len(c.Indices), len(c.Batches), c.state()}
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
// when nothing in it changed. It keeps the fonts and textures it drew
// alive; the GPU reads their versions as they are when replayed.
type Recording struct {
	vertices []Vertex
	// indices are as drawn, from base, the range's first vertex in the
	// list it was drawn in; batches' First count from its first index.
	indices []uint32
	base    uint32
	batches []Batch
	state   state
	ok      bool
}

// Ok reports whether r holds a range Replay can draw.
func (r *Recording) Ok() bool { return r.ok }

// Forget empties r, keeping its room: it replays nothing.
func (r *Recording) Forget() {
	r.ok = false
	r.vertices, r.indices, r.batches = r.vertices[:0], r.indices[:0], r.batches[:0]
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
// straddles either mark.
func (c *List) RecordRange(from, to Mark, r *Recording) bool { return c.recordRange(from, to, r, nil) }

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
	first := max(from.batches-1, 0)
	for _, b := range c.Batches[first:to.batches] {
		start, end := max(b.First, from.indices), min(b.First+b.Count, to.indices)
		if end <= start {
			continue
		}
		if !keepable(&b, passes) {
			return false
		}
		b.First, b.Count = start-from.indices, end-start
		r.batches = append(r.batches, b)
	}
	r.vertices = append(r.vertices, c.Vertices[from.vertices:to.vertices]...)
	r.indices = append(r.indices, c.Indices[from.indices:to.indices]...)
	r.base = vertexIndex(from.vertices)
	r.state, r.ok = from.state, true
	return true
}

// Replay draws r again at the end of c, merging its first batch into c's
// open one where drawing it would have, and reports whether it did. At
// the vertex it was recorded at, as a still frame is, its indices are
// copied as they are; elsewhere they are moved to c's end. It
// draws nothing, reporting false, when r holds nothing replayable or c's
// state is not the one r was recorded under.
func (c *List) Replay(r *Recording) bool {
	if !r.ok || c.state() != r.state {
		return false
	}
	c.replay(r)
	return true
}

// ReplayAround replays parts in turn, the ranges of one drawing recorded
// around its gaps, calling fill with a gap's number between two, and
// reports whether it did: not when a part holds nothing replayable or c's
// state is not the one the first part was recorded under. A fill leaves
// c's state as it found it; where one does not, what the replay drew is
// taken back.
func (c *List) ReplayAround(parts []Recording, fill func(gap int)) bool {
	if len(parts) == 0 {
		return false
	}
	for i := range parts {
		if !parts[i].ok {
			return false
		}
	}
	want := parts[0].state
	if c.state() != want {
		return false
	}
	vertices, indices, batches := len(c.Vertices), len(c.Indices), len(c.Batches)
	var open Batch
	if batches > 0 {
		open = c.Batches[batches-1]
	}
	for i := range parts {
		if i > 0 {
			fill(i - 1)
			if c.state() != want {
				c.Vertices, c.Indices, c.Batches = c.Vertices[:vertices], c.Indices[:indices], c.Batches[:batches]
				if batches > 0 {
					c.Batches[batches-1] = open
				}
				return false
			}
		}
		c.replay(&parts[i])
	}
	return true
}

func (c *List) replay(r *Recording) {
	base, at := vertexIndex(len(c.Vertices)), len(c.Indices)
	c.Vertices = append(c.Vertices, r.vertices...)
	if base == r.base {
		c.Indices = append(c.Indices, r.indices...)
	} else {
		for _, i := range r.indices {
			c.Indices = append(c.Indices, i-r.base+base)
		}
	}
	for k, b := range r.batches {
		b.First += at
		if k == 0 && c.merges(b) {
			open := &c.Batches[len(c.Batches)-1]
			if open.Atlas == nil {
				open.Atlas = b.Atlas
			}
			if open.ImageCount == 0 {
				open.Images, open.ImageCount = b.Images, b.ImageCount
			}
			open.Count += b.Count
			continue
		}
		c.Batches = append(c.Batches, b)
	}
}

// merges reports whether b can extend c's open batch: drawn right after
// it, with a font it can take, the same images in the same slots (or
// either without any), and the same blend, clip and mask.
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
		open.Cut == b.Cut
}

// SameState reports whether c's state is the one it had at m.
func (c *List) SameState(m Mark) bool { return c.state() == m.state }
