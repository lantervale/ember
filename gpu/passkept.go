package gpu

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/render"
)

// passStamp is what a pass's texture holds: the list it drew, at the version
// drawn and its size, the pictures and images it read, at theirs, and its
// effects, at theirs. A pass whose stamp is the one it was drawn with keeps
// its texture instead of drawing again (decision 0314).
type passStamp struct {
	list          *draw.List
	version       uint64
	width, height int
	screen        geom.Vec2
	time          float32
	inputs        []inputStamp
	effects       []effectStamp
}

// inputStamp is a texture a pass read, at its version: a pass's at the
// times it was drawn, an image's at the times it was written.
type inputStamp struct {
	texture *render.Texture
	version uint64
}

// effectStamp is an effect a pass ran, at its version.
type effectStamp struct {
	effect  *render.Effect
	version uint64
}

// same reports whether s and o stamp the same drawing.
func (s *passStamp) same(o *passStamp) bool {
	if s.list != o.list || s.version != o.version || s.time != o.time {
		return false
	}
	if s.width != o.width || s.height != o.height || s.screen != o.screen {
		return false
	}

	return slices.Equal(s.inputs, o.inputs) && slices.Equal(s.effects, o.effects)
}

// take copies o into s, reusing s's room, where nothing of what it held stays.
func (s *passStamp) take(o *passStamp) {
	clear(s.inputs)
	clear(s.effects)
	s.inputs = append(s.inputs[:0], o.inputs...)
	s.effects = append(s.effects[:0], o.effects...)
	inputs, effects := s.inputs, s.effects

	*s = *o
	s.inputs, s.effects = inputs, effects
}

// hold notes that the target was drawn now, the drawing-th of the renderer, with stamp
// when stamped. The renderer counts the drawings, not the target: a target made again
// at another size would count from one again, and a stamp that read the old one at
// its first drawing would match the new one at its first.
func (t *passTarget) hold(stamp *passStamp, stamped bool, drawing uint64) {
	t.result = drawing
	t.held = stamped
	if stamped {
		t.drawn.take(stamp)
	}
}

// stampOf fills into with p's stamp and reports whether p can be stamped:
// not when it draws recordings by reference, a lit batch, or a light's glow,
// which change under it.
func (r *webgpu2D) stampOf(p *draw.Pass, into *passStamp) bool {
	c := p.List
	clear(into.inputs)
	clear(into.effects)
	*into = passStamp{
		list:    c,
		version: c.Version(),
		width:   p.Width,
		height:  p.Height,
		screen:  p.Screen,
		time:    c.Time(),
		inputs:  into.inputs[:0],
		effects: into.effects[:0],
	}
	if len(c.Refs) > 0 {
		return false
	}
	for i := range c.Batches {
		if !r.stampBatch(&c.Batches[i], into) {
			return false
		}
	}
	for _, eff := range p.Effects {
		if eff == nil {
			continue
		}
		into.effects = append(into.effects, effectStamp{effect: eff, version: eff.Version()})
	}

	return true
}

// stampBatch adds what b reads to into, and reports whether b can be
// stamped.
func (r *webgpu2D) stampBatch(b *draw.Batch, into *passStamp) bool {
	if b.Lit {
		return false
	}
	if !r.stampInput(b.Mask, into) || !r.stampInput(b.Cut.Mask, into) {
		return false
	}
	for _, tex := range b.Images[:b.ImageCount] {
		if !r.stampInput(tex, into) {
			return false
		}
	}

	return true
}

// stampInput adds tex, a texture a batch reads, to into at its version, and
// reports whether it can be stamped; no texture is nothing to add.
func (r *webgpu2D) stampInput(tex *render.Texture, into *passStamp) bool {
	if tex == nil {
		return true
	}
	version, ok := r.inputVersion(tex)
	if !ok {
		return false
	}
	into.inputs = append(into.inputs, inputStamp{texture: tex, version: version})

	return true
}

// inputVersion is the version of what a pass reads from tex: a pass's
// count of drawings, an image's count of writes; none for a light's glow,
// drawn with the lights.
func (r *webgpu2D) inputVersion(tex *render.Texture) (uint64, bool) {
	if t, ok := r.targets[tex]; ok {
		return t.result, true
	}
	if _, ok := r.lights.glows[tex]; ok {
		return 0, false
	}

	return tex.Version(), true
}
