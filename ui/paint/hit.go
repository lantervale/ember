package paint

import (
	"fmt"
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/cull"
)

// HitTest is the element box at p, in the root's space, that paints on
// top there: the last one painted whose border box holds p, within its
// clips and through its transforms. Hidden boxes and text runs never are,
// but transparent ones are, as in CSS.
// Controls, if given, finds modal dialogs, whose backdrop takes the page's
// pointer.
func HitTest(t *box.Tree, p geom.Vec2, opts ...Option) *box.Box {
	mode := cull.Now()
	hit, _ := hitTest(t, p, opts, mode == cull.Off)
	if mode == cull.Check {
		if whole, _ := hitTest(t, p, opts, true); whole != hit {
			cull.Differ(fmt.Sprintf("the box hit at %v: %s, %s walking every box", p, named(hit), named(whole)))
		}
	}
	return hit
}

// HitWithin is where p falls in the element box HitTest finds there, from the corner of its content
// box, as that box is before any transform. It is false where HitTest finds none.
func HitWithin(t *box.Tree, p geom.Vec2, opts ...Option) (geom.Vec2, bool) {
	pt := scan(t, opts, p, true, cull.Now() == cull.Off)
	if pt == nil {
		return geom.Vec2{}, false
	}
	defer pt.free(&scanners)

	b := pt.found
	if b == nil {
		return geom.Vec2{}, false
	}

	return pt.foundAt.Sub(geom.V2(b.Border.Left+b.Padding.Left, b.Border.Top+b.Padding.Top)), true
}

// hitTest is HitTest walking every box when whole, else only those whose
// ink holds p, and how many boxes under the root the walk reached.
func hitTest(t *box.Tree, p geom.Vec2, opts []Option, whole bool) (*box.Box, int) {
	pt := scan(t, opts, p, true, whole)
	if pt == nil {
		return nil, 0
	}
	defer pt.free(&scanners)
	hit := pt.found
	for _, pp := range pt.popups {
		if pt.place(pp).rect.Contains(p) {
			hit = pp.b
		}
	}
	return hit, pt.reached
}

// probed is told, on a hit test's walk, of each element box painted at r
// in the current space: the last holding point is the hit, but for one
// with pointer-events: none, and a row of a table or a group of them, which
// Chrome never hits: between its cells the table is.
func (p *painter) probed(b *box.Box, r geom.Rect) {
	if st := shown(b); !p.pointless && (st == nil || !st.PointerNone && !holdsCells(st)) && p.probe.holds(p.point, r) {
		p.found = b
		p.foundAt = p.probe.xf.Inverse().Xform(p.point).Sub(geom.V2(r.X, r.Y))
		if p.every {
			p.all = append(p.all, b)
		}
	}
}

func holdsCells(st *computed.Computed) bool {
	switch st.TablePart { //nolint:exhaustive // the others are hit
	case computed.TableRow, computed.TableRowGroup, computed.TableHeaderGroup, computed.TableFooterGroup:
		return true
	}

	return false
}

// HitAll are the element boxes at p that HitTest would find, one under the other once those
// before it are gone: the one on top first. A box in several pieces is there for each of them
// that holds p.
func HitAll(t *box.Tree, p geom.Vec2, opts ...Option) []*box.Box {
	every := func(pt *painter) { pt.every = true }
	pt := scan(t, append(slices.Clone(opts), every), p, true, cull.Now() == cull.Off)
	if pt == nil {
		return nil
	}
	defer pt.free(&scanners)

	hits := pt.all
	for _, pp := range pt.popups {
		if pt.place(pp).rect.Contains(p) {
			hits = append(hits, pp.b)
		}
	}
	slices.Reverse(hits)

	return hits
}

// probe is a Surface that draws nothing, keeping only the transform and
// the clips, for hit testing.
type probe struct {
	xf    geom.Transform2D
	clips []probeClip
}

type probeClip struct {
	rect  geom.Rect
	radii [4]float32
	back  geom.Transform2D
	shape *clipShape
}

// holds reports whether p, in the root's space, is inside the clip: its pixel reaches the clip's
// rect, and with radii, p is within its rounded corners, or with a shape, in that shape.
func (c probeClip) holds(p geom.Vec2) bool {
	q := c.back.Xform(p)
	if c.shape != nil {
		return c.shape.holds(q)
	}
	if !reaches(c.rect, c.back, p) {
		return false
	}
	r := c.rect
	for i, corner := range cornersOf(r) {
		k := c.radii[i]
		if k <= 0 {
			continue
		}
		sx, sy := float32(1), float32(1)
		if i == 1 || i == 2 {
			sx = -1
		}
		if i >= 2 {
			sy = -1
		}
		centre := geom.V2(corner.X+sx*k, corner.Y+sy*k)
		d := q.Sub(centre)
		if d.X*sx < 0 && d.Y*sy < 0 && d.X*d.X+d.Y*d.Y > k*k {
			return false
		}
	}
	return true
}

// holds reports whether p, in the root's space, is in r in the current
// space and in every clip in theirs.
func (s *probe) holds(p geom.Vec2, r geom.Rect) bool {
	for _, c := range s.clips {
		if !c.holds(p) {
			return false
		}
	}

	return reaches(r, s.xf.Inverse(), p)
}

// reaches is whether the pixel from p, a point right and down of it in the root's space, taken
// back into r's space, overlaps r: how Blink hits a box, turned or not, whatever the screen's
// scale. A point less than a pixel before a box's edge hits it, and an empty box is never hit.
func reaches(r geom.Rect, back geom.Transform2D, p geom.Vec2) bool {
	if r.W <= 0 || r.H <= 0 {
		return false
	}

	q := pixelIn(back, p)
	if upright := back.X.Y == 0 && back.Y.X == 0; upright {
		return overlaps(spanOf(q), r)
	}

	box := cornersOf(r)
	for _, axis := range [4]geom.Vec2{geom.V2(1, 0), geom.V2(0, 1), perp(q[1].Sub(q[0])), perp(q[3].Sub(q[0]))} {
		a0, a1 := spread(axis, q[:])
		b0, b1 := spread(axis, box[:])
		if a1 <= b0 || b1 <= a0 {
			return false
		}
	}
	return true
}

// pixelIn are the corners of the pixel from p, in the root's space, taken back by back.
func pixelIn(back geom.Transform2D, p geom.Vec2) [4]geom.Vec2 {
	corners := cornersOf(geom.Rect{X: p.X, Y: p.Y, W: 1, H: 1})
	for i, corner := range corners {
		corners[i] = back.Xform(corner)
	}

	return corners
}

func perp(v geom.Vec2) geom.Vec2 { return geom.V2(-v.Y, v.X) }

// spread is the least and the most of the points' projections on axis.
func spread(axis geom.Vec2, pts []geom.Vec2) (float32, float32) {
	lo, hi := pts[0].Dot(axis), pts[0].Dot(axis)
	for _, v := range pts[1:] {
		d := v.Dot(axis)
		lo, hi = min(lo, d), max(hi, d)
	}
	return lo, hi
}

// hits is whether p itself is in r, its left and top edges in, its right and bottom ones out.
func hits(r geom.Rect, p geom.Vec2) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

func (s *probe) PushClip(r geom.Rect) {
	s.clips = append(s.clips, probeClip{rect: r, back: s.xf.Inverse()})
}

// PushClipRounded is a rounded clip, turned with what it cuts, as the
// draw list draws it (decision 0216).
func (s *probe) PushClipRounded(r geom.Rect, radii [4]float32) {
	s.clips = append(s.clips, probeClip{rect: r, radii: radii, back: s.xf.Inverse()})
}

// PushClipMask is a picture's clip, hit as its rect: paint's own masks
// come through pushShape, whose outline is hit exactly.
func (s *probe) PushClipMask(r geom.Rect, _ *twod.Texture) { s.PushClip(r) }

func (s *probe) pushShape(c *clipShape) {
	s.clips = append(s.clips, probeClip{rect: c.bounds, back: s.xf.Inverse(), shape: c})
}
func (s *probe) PopClip()                                                     { s.clips = s.clips[:len(s.clips)-1] }
func (s *probe) Transform() geom.Transform2D                                  { return s.xf }
func (s *probe) SetTransform(t geom.Transform2D)                              { s.xf = t }
func (s *probe) Rect(geom.Rect, color.Color)                                  {}
func (s *probe) RoundRect(geom.Rect, float32, color.Color)                    {}
func (s *probe) Border(geom.Rect, float32, float32, color.Color)              {}
func (s *probe) Glow(geom.Rect, float32, float32, color.Color)                {}
func (s *probe) Image(geom.Rect, *twod.Texture, geom.Rect, color.Color)       {}
func (s *probe) SmoothImage(geom.Rect, *twod.Texture, geom.Rect, color.Color) {}
func (s *probe) GradientRamp(geom.Rect, [4]float32, *twod.Texture, int, geom.Vec3, float32, color.Color) {
}
func (s *probe) NinePatch(geom.Rect, *twod.Texture, float32, float32, float32, float32, color.Color) {
}
func (s *probe) Line(geom.Vec2, geom.Vec2, float32, color.Color)           {}
func (s *probe) Circle(geom.Vec2, float32, color.Color)                    {}
func (s *probe) RoundRectCorners(geom.Rect, [4]float32, color.Color)       {}
func (s *probe) BorderCorners(geom.Rect, [4]float32, float32, color.Color) {}
func (s *probe) TrianglesColored([]geom.Vec2, []color.Color, []int)        {}
func (s *probe) Triangles([]geom.Vec2, []int, color.Color)                 {}
func (s *probe) Text(geom.Vec2, string, ...twod.TextOption) geom.Vec2      { return geom.Vec2{} }

// cornersOf are r's corners clockwise from the top-left, as radii and
// clips number them.
func cornersOf(r geom.Rect) [4]geom.Vec2 {
	return [4]geom.Vec2{{X: r.X, Y: r.Y}, {X: r.X + r.W, Y: r.Y}, {X: r.X + r.W, Y: r.Y + r.H}, {X: r.X, Y: r.Y + r.H}}
}
