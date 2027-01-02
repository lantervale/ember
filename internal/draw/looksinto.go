package draw

import (
	"slices"

	"github.com/lantervale/ember/geom"
)

// through is ts with what a picture of passes holds in the picture's place, where it is drawn plainly: the
// one shows in the rect r what the other does. A frame drawn a screen ahead draws a group through a picture
// for a box out of sight that blends in it, where a whole drawing has it straight. Where a box blends in
// sight the picture stays, and what lies over the last such box alone is taken out of it.
func through(ts []triangle, passes []*Pass, r geom.Rect, tol float32) []triangle {
	out := make([]triangle, 0, len(ts))
	for i := 0; i < len(ts); i++ {
		p := plainly(ts[i], passes)
		if p == nil || i+1 == len(ts) {
			out = append(out, ts[i])
			continue
		}

		held := cutTo(through(heldIn(ts[i], p), passes, r, tol), r, tol)
		over := 0
		for k, t := range held {
			if t.blends() {
				over = k + 1
			}
		}
		if over > 0 {
			out = append(out, ts[i], ts[i+1])
		}
		out = append(out, held[over:]...)
		i++
	}

	return out
}

// plainly is the one of passes that t is half of the picture of, nil for any other triangle and for a
// picture drawn through an effect, a mask or a round clip, or blended.
func plainly(t triangle, passes []*Pass) *Pass {
	if !t.b.alone || t.b.ImageCount != 1 || t.blends() || t.b.Mask != nil || !t.b.Cut.IsZero() || !t.b.Round.IsZero() {
		return nil
	}
	if Kind(t.v[0].Shape.X) != KindImage {
		return nil
	}

	at := slices.IndexFunc(passes, func(p *Pass) bool { return p.Target == t.image })
	if at < 0 || len(passes[at].Effects) > 0 {
		return nil
	}

	return passes[at]
}

// heldIn is what p holds, where its picture shows it, which t is half of: a half is as wide and as high.
func heldIn(t triangle, p *Pass) []triangle {
	quad := t.bounds()
	at := Placement{Offset: geom.V2(quad.X, quad.Y), Clip: quad, Clipped: true}
	if t.b.Clipped {
		at.Clip = intersect(at.Clip, t.b.Clip)
	}

	held := p.List.triangles(Mark{}, p.List.Mark())
	for i := range held {
		held[i].b = at.Place(held[i].b)
		for k := range held[i].v {
			held[i].v[k] = at.vertex(held[i].v[k])
		}
	}

	return held
}

// blends reports whether t takes its colours with those under it otherwise than by lying over them.
func (t triangle) blends() bool { return t.b.Blend != Alpha || t.b.Mix != 0 }
