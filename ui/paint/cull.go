package paint

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// culled reports whether ink, in the root's space under the surface's
// transform now, misses what shows of e: the viewport and every clip of
// e's chain met in that same space. Under another transform only the
// clips met in it count, so nothing is culled by where it was before a
// transform moved it. A scan culls what its point misses, everything
// when it has no point. Ink not culled is checked against the live parts
// drawn before it (cover).
func (p *painter) culled(e entry, ink geom.Rect) bool {
	return p.missed(e, ink)
}

// missed is culled's test alone, for ink that must not count as covering
// a live part.
func (p *painter) missed(e entry, ink geom.Rect) bool {
	if p.probing {
		if xf := p.s.Transform(); !shifted(xf) {
			return p.pointless || !reaches(ink, xf.Inverse(), p.point)
		}
		return p.pointless || !ink.Contains(p.s.Transform().Inverse().Xform(p.point))
	}
	view, bounded := p.view(e.clip)
	return bounded && !shows(ink, view)
}

// view is what shows through the clip c in the space of the surface's
// transform now: the viewport, when that is the root's space, within
// every clip of c's chain met in that space; unbounded when nothing
// bounds it there.
func (p *painter) view(c *clip) (geom.Rect, bool) {
	xf := p.s.Transform()
	view, bounded := geom.Rect{}, false
	if xf == p.base {
		view, bounded = p.viewport, true
	}
	for ; c != nil; c = c.parent {
		if c.xf != xf {
			continue
		}
		if !bounded {
			view, bounded = c.rect, true
			continue
		}
		view = intersect(view, c.rect)
	}
	if bounded && p.spread > 0 {
		view = grow(view, p.spread)
	}
	return view, bounded
}

// shows reports whether any of ink lies in view; none does in an empty
// one, wherever its clips left its corner.
func shows(ink, view geom.Rect) bool {
	return view.W > 0 && view.H > 0 && overlaps(ink, view)
}

func intersect(a, b geom.Rect) geom.Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	return geom.Rect{X: x0, Y: y0, W: max(x1-x0, 0), H: max(y1-y0, 0)}
}

func overlaps(a, b geom.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// inkOf is what an element's decoration may cover: its border box grown
// by its outer shadows' reach, and by how far its border image stands out.
func inkOf(e entry, st *computed.Computed) geom.Rect {
	r := geom.Rect{X: e.at.X, Y: e.at.Y, W: e.b.Size.X, H: e.b.Size.Y}
	for _, f := range e.b.Fragments {
		r = union(r, geom.Rect{X: e.at.X + f.X, Y: e.at.Y + f.Y, W: f.W, H: f.H})
	}
	out := outsets(st.BorderImageOutset, st.Border)
	image := geom.Rect{X: r.X - out.Left, Y: r.Y - out.Top, W: r.W + out.Left + out.Right, H: r.H + out.Top + out.Bottom}

	return union(grow(r, shadowReach(st.Shadows)), image)
}

// fewLines is how many lines a text is painted whole with, whatever of it shows: finding those in
// view would cost what it saves.
const fewLines = 64

// linesInView are the lines [first, end) of e's text that may show, all of them for a text of few.
// Those between two that show are among them, as the text of several columns has it. The text of a
// field is painted whole: its selection counts its lines from the first.
func (p *painter) linesInView(e entry, st *computed.Computed) (int, int) {
	lines := e.b.Lines
	view, bounded := p.view(e.clip)
	if len(lines) <= fewLines || !bounded || e.b.Parent != nil && p.editing(e.b.Parent) != nil {
		return 0, len(lines)
	}

	view = grow(view, textReach(e, st))
	shows := func(f box.Fragment) bool { return overlaps(lineAt(e, f), view) }
	first := slices.IndexFunc(lines, shows)
	if first < 0 {
		return 0, 0
	}
	end := len(lines)
	for !shows(lines[end-1]) {
		end--
	}

	return first, end
}

// lineAt is where the line f of e's text stands.
func lineAt(e entry, f box.Fragment) geom.Rect {
	return geom.Rect{X: e.at.X + f.Rect.X, Y: e.at.Y + f.Rect.Y, W: f.Rect.W, H: f.Rect.H}
}

// textReach is how far the text of e may draw past its line boxes: its glyphs overhang them by up
// to an em, and it has its decorations and shadows.
func textReach(e entry, st *computed.Computed) float32 {
	reach := max(st.Font.Size, decorationReach(st)) + max(shadowReach(st.TextShadows), shadowReach(st.SelectionShadows))
	for _, f := range e.b.Lines {
		if f.Style != nil || f.Ellipsis {
			s := styleOf(e.b, &f)
			reach = max(reach, max(s.Font.Size, decorationReach(s))+shadowReach(s.TextShadows))
		}
	}

	return reach
}

// textInk is what a text run's lines may cover, as far as they reach.
func textInk(e entry, st *computed.Computed) geom.Rect {
	var r geom.Rect
	for i, f := range e.b.Lines {
		l := lineAt(e, f)
		if i == 0 {
			r = l
		} else {
			r = union(r, l)
		}
	}
	return grow(r, textReach(e, st))
}

// shadowReach is how far outer shadows reach past their box.
func shadowReach(shadows []computed.Shadow) float32 {
	var d float32
	for _, sh := range shadows {
		if !sh.Inset {
			d = max(d, max(abs(sh.X), abs(sh.Y))+sh.Spread+1.5*sh.Blur)
		}
	}
	return d
}

func union(a, b geom.Rect) geom.Rect {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
