package gpu

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// A page under a backdrop filter is a picture that ends there, and is shown whole at the start of the next.
// The next goes on in the texture of the first, on what it holds, where no one reads the first after it:
// one texture and one page drawn, in place of one more of each for every filter.

// goesOn is, for each of passes that goes on in the texture of one before it, that one's target. others
// are the lists drawn after the passes.
func goesOn(passes []*draw.Pass, others []*draw.List) map[*render.Texture]*render.Texture {
	var on map[*render.Texture]*render.Texture
	for i, p := range passes {
		before := startsWith(passes[:i], p)
		if before == nil || readAgain(before.Target, p, passes[i+1:], others) {
			continue
		}
		if on == nil {
			on = map[*render.Texture]*render.Texture{}
		}
		on[p.Target] = before.Target
	}

	return on
}

// startsWith is the pass of before that p begins by drawing whole and as it is, on a surface of the same
// size, and that lives for this frame alone (draw.Pass.Passing); nil for none.
func startsWith(before []*draw.Pass, p *draw.Pass) *draw.Pass {
	c := p.List
	if len(p.Effects) > 0 || len(c.Batches) == 0 || len(c.Refs) > 0 && c.Refs[0].Batch == 0 {
		return nil
	}
	first := &c.Batches[0]
	plain := first.ImageCount == 1 && first.Count == quadIndices && first.Blend == draw.Alpha && first.Mask == nil &&
		first.Mix == 0 && first.Cut.IsZero() && first.Round.IsZero() && !first.Lit
	if !plain || !covers(c, first, p.Screen) {
		return nil
	}
	for _, earlier := range before {
		if earlier.Target != first.Images[0] {
			continue
		}
		if !earlier.Passing {
			return nil // another window may read it, or a pass before it
		}
		same := earlier.Width == p.Width && earlier.Height == p.Height && earlier.Screen == p.Screen
		if !same || len(earlier.Effects) > 0 {
			return nil
		}

		return earlier
	}

	return nil
}

// quadIndices is how many indices a rectangle has.
const quadIndices = 6

// covers reports whether b, a rectangle of c, shows the whole of its picture over all of screen, uncut and in
// its own colours.
func covers(c *draw.List, b *draw.Batch, screen geom.Vec2) bool {
	whole := geom.Rect{W: screen.X, H: screen.Y}
	if b.Clipped && draw.Intersect(b.Clip, whole) != whole {
		return false
	}
	for _, i := range c.Indices[b.First : b.First+b.Count] {
		v := &c.Vertices[i]
		if v.Color != color.White || v.Pos != geom.V2(v.UV.X*screen.X, v.UV.Y*screen.Y) {
			return false
		}
		if v.UV.X != 0 && v.UV.X != 1 || v.UV.Y != 0 && v.UV.Y != 1 {
			return false
		}
	}

	return true
}

// readAgain reports whether target is read by p past its first batch, by a pass after p or by others.
func readAgain(target *render.Texture, p *draw.Pass, after []*draw.Pass, others []*draw.List) bool {
	if reads(p.List.Batches[1:], target) || refsRead(p.List, target) {
		return true
	}
	for _, later := range after {
		if reads(later.List.Batches, target) || refsRead(later.List, target) {
			return true
		}
	}
	for _, list := range others {
		if list != nil && (reads(list.Batches, target) || refsRead(list, target)) {
			return true
		}
	}

	return false
}

func refsRead(c *draw.List, target *render.Texture) bool {
	for _, ref := range c.Refs {
		_, _, batches := ref.Rec.Data()
		if reads(batches, target) {
			return true
		}
	}

	return false
}

func reads(batches []draw.Batch, target *render.Texture) bool {
	for i := range batches {
		b := &batches[i]
		if b.Mask == target || b.Cut.Mask == target {
			return true
		}
		for _, image := range b.Images[:b.ImageCount] {
			if image == target {
				return true
			}
		}
	}

	return false
}

// stale is which of passes are to be drawn anew. One that another goes on from is, too, as soon as anything
// that reads it is: its texture holds what came after.
func (r *webgpu2D) stale(passes []*draw.Pass) []bool {
	anew := make([]bool, len(passes))
	drawn := map[*render.Texture]bool{}
	mark := func(i int) {
		anew[i] = true
		drawn[passes[i].Target] = true
	}
	for i, p := range passes {
		held := r.targets[p.Target]
		if !r.stampOf(p, &r.stamp) || !held.held || !held.drawn.same(&r.stamp) {
			mark(i)
		}
	}

	for again := true; again; {
		again = false
		for i, p := range passes {
			if anew[i] {
				continue
			}
			if r.readsAny(p, drawn) || r.goneOnFrom(p) && r.readByAny(p.Target, passes, anew) {
				mark(i)
				again = true
			}
		}
	}

	return anew
}

// readsAny reports whether p reads one of targets.
func (r *webgpu2D) readsAny(p *draw.Pass, targets map[*render.Texture]bool) bool {
	for target := range targets {
		if reads(p.List.Batches, target) || refsRead(p.List, target) {
			return true
		}
	}

	return false
}

// goneOnFrom reports whether another pass goes on in the texture of p.
func (r *webgpu2D) goneOnFrom(p *draw.Pass) bool {
	of := r.targets[p.Target]
	for _, t := range r.targets {
		if t.from == of {
			return true
		}
	}

	return false
}

// readByAny reports whether one of passes that is drawn anew reads target.
func (r *webgpu2D) readByAny(target *render.Texture, passes []*draw.Pass, anew []bool) bool {
	for i, p := range passes {
		if anew[i] && (reads(p.List.Batches, target) || refsRead(p.List, target)) {
			return true
		}
	}

	return false
}
