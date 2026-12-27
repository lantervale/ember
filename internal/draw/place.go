package draw

import "github.com/lantervale/ember/geom"

// Placement is where a List draws a recording it refers to, other than
// where it was recorded: moved by Offset, in points, and cut to Clip when
// Clipped (decision 0286). The GPU applies it as it draws the recording's
// buffers, so a frame that only moves what it drew uploads nothing.
type Placement struct {
	Offset  geom.Vec2
	Clip    geom.Rect
	Clipped bool
}

// IsZero reports whether p leaves a recording where it was.
func (p Placement) IsZero() bool { return p == Placement{} }

// vertex is v moved by p.
func (p Placement) vertex(v Vertex) Vertex {
	v.Pos = v.Pos.Add(p.Offset)

	return v
}

// Place is b drawn under p: its clips moved with it, and cut to p's. The
// GPU draws a referred recording's batches placed so.
func (p Placement) Place(b Batch) Batch {
	if p.Offset != (geom.Vec2{}) {
		b = p.moved(b)
	}
	if p.Clipped {
		if b.Clipped {
			b.Clip = intersect(b.Clip, p.Clip)
		} else {
			b.Clip, b.Clipped = p.Clip, true
		}
	}

	return b
}

// moved is t, a map from points of the screen, for points moved by d:
// it maps a moved point where t mapped the point.
func moved(t geom.Transform2D, d geom.Vec2) geom.Transform2D {
	t.Origin = t.Origin.Sub(t.BasisXform(d))

	return t
}

// intersect is the rectangle in both a and b, empty when they miss.
func intersect(a, b geom.Rect) geom.Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)

	return geom.Rect{X: x0, Y: y0, W: max(x1-x0, 0), H: max(y1-y0, 0)}
}

// CutSince cuts what c drew since m to clip: the batches' clips and the
// placements of the recordings referred to, a batch open at m split
// there so what was drawn before stays as it was. A frame painted past
// the viewport for a chunk (decision 0286) is cut to the viewport so.
func (c *List) CutSince(m Mark, clip geom.Rect) {
	first := c.splitAt(m)
	for i := first; i < len(c.Batches); i++ {
		b := &c.Batches[i]
		if b.Clipped {
			b.Clip = intersect(b.Clip, clip)
		} else {
			b.Clip, b.Clipped = clip, true
		}
	}
	for i := m.refs; i < len(c.Refs); i++ {
		p := &c.Refs[i].Placement
		if p.Clipped {
			p.Clip = intersect(p.Clip, clip)
		} else {
			p.Clip, p.Clipped = clip, true
		}
	}
}

// splitAt splits the batch that straddles m, if one does, and gives the
// index of the first batch drawn since m.
func (c *List) splitAt(m Mark) int {
	if m.batches == 0 {
		return 0
	}
	open := &c.Batches[m.batches-1]
	if open.First+open.Count <= m.indices {
		return m.batches
	}
	after := *open
	after.First, after.Count = m.indices, open.First+open.Count-m.indices
	open.Count = m.indices - open.First
	c.Batches = append(c.Batches, Batch{})
	copy(c.Batches[m.batches+1:], c.Batches[m.batches:])
	c.Batches[m.batches] = after
	for i := range c.Refs {
		if c.Refs[i].Batch >= m.batches {
			c.Refs[i].Batch++
		}
	}
	if c.sealed >= m.batches {
		c.sealed++
	}

	return m.batches
}

// moved is b with its clips moved by p's offset: the clip rectangle it
// has, its rounded clip and the transforms to its masks. A rounded clip
// in its own space moves by its map there alone: its rect is in that
// space, where the offset means nothing.
func (p Placement) moved(b Batch) Batch {
	if b.Clipped {
		b.Clip.X += p.Offset.X
		b.Clip.Y += p.Offset.Y
	}
	if b.Round.Local() {
		b.Round.ToLocal = moved(b.Round.ToLocal, p.Offset)
	} else if b.Round.Rect.W > 0 {
		b.Round.Rect.X += p.Offset.X
		b.Round.Rect.Y += p.Offset.Y
	}
	if !b.Cut.IsZero() {
		b.Cut.ToMask = moved(b.Cut.ToMask, p.Offset)
	}
	if b.Mix != 0 {
		b.ToBackdrop = moved(b.ToBackdrop, p.Offset)
	}

	return b
}
