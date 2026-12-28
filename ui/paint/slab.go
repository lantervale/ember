package paint

import (
	"iter"
	"math"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// slabHeight is how far down a flow a slab reaches, in points (decision
// 0286): the boxes of a flow that follow one another within it are a slab,
// a chunk kept by reference, so a change inside a long flow draws again the
// slabs it lies in and the rest is drawn by reference. A third of a screen
// or so: a hover draws a few hundred boxes again, not a page's thousands.
const slabHeight = 256

// bandOf is the band of slabHeight that down, a way down a flow, is in.
func bandOf(down float32) int { return int(math.Floor(float64(down / slabHeight))) }

// slabKey tells a slab from the others of its flow: the pass of the flow it
// is of, and the band it started in. A flow's slabs in a pass are its boxes
// in their order, cut where the flow has come to a band further down than
// before; one further up stays with those it comes after. So the slabs drawn in
// turn are the flow drawn whole, and a slab keeps its boxes when the page
// scrolls, as the bands are of the flow's own top.
type slabKey struct {
	pass flowPass
	band int
}

// reach is a way down a flow, from top to bottom: for a slab, from where
// the first of its boxes starts to where the last does.
type reach struct{ top, bottom float32 }

// startsIn reports whether a box of a slab that reaches r can start in o,
// what a box takes of the flow.
func (r reach) startsIn(o reach) bool {
	return o.top <= r.bottom && (r.top < o.bottom || r.top <= o.top)
}

// slabbed reports whether e's flow is cut into slabs: a composed paint
// outside every picture and every moving context, of an element taller than
// a band that draws no marks of its own and no collapsed borders over its
// flow.
func (p *painter) slabbed(e entry) bool {
	if p.live == nil || !p.live.composed || p.probing || p.pictures > 0 || p.live.moves() {
		return false
	}

	return e.b.Kind == box.Element && e.b.Size.Y > slabHeight && !marked(e.b) && e.b.Collapsed == nil
}

// moves reports whether a context begun and not ended is drawn again each
// frame, or placed by its translation: what it holds is drawn with it.
func (l *LiveSet) moves() bool {
	for _, i := range l.open {
		if l.nodes[i].moving || l.nodes[i].translating {
			return true
		}
	}
	return false
}

// inSlabs draws e's flow in slabs, pass by pass.
func (p *painter) inSlabs(e entry, l *layers, alpha float32, pseudo bool) {
	l.sortPasses()
	for pass := range flowPasses {
		p.ownPass(pass, e, alpha)
		for key, own := range l.slabs(pass, e.at.Y) {
			p.inSlab(livePart{kind: liveSlab, e: e, alpha: alpha, pseudo: pseudo, slab: key}, own)
		}
	}
}

// slabs are the slabs of a flow in pass, its passes sorted, in their order:
// what each holds, till the next. top is where the flow's element starts.
func (l *layers) slabs(pass flowPass, top float32) iter.Seq2[slabKey, *layers] {
	return func(yield func(slabKey, *layers) bool) {
		if l.in&(1<<pass) == 0 {
			return
		}
		flow := l.flow
		if pass == passFloats {
			flow = l.floats
		}

		own := newLayers()
		defer own.free()
		key, down := slabKey{pass: pass}, math.MinInt
		for i, c := range flow {
			// by every box of the flow: one that leaves a pass moves no other to another slab
			down = max(down, bandOf(c.at.Y-top))
			if pass != passFloats && l.passes[i]&(1<<pass) == 0 {
				continue
			}
			if own.in != 0 && down > key.band {
				if !yield(key, own) {
					return
				}
				own.empty()
			}
			key.band = down
			own.hold(c, pass)
		}
		yield(key, own)
	}
}

// starts is the reach of the slab that l holds, of a flow that starts at top.
func (l *layers) starts(top float32) reach {
	r := reach{top: float32(math.Inf(1)), bottom: float32(math.Inf(-1))}
	for _, held := range [][]entry{l.flow, l.floats} {
		for _, c := range held {
			down := c.at.Y - top
			r = reach{top: min(r.top, down), bottom: max(r.bottom, down)}
		}
	}

	return r
}

// hold adds c, a box of a flow or a float of it, to what l holds for pass.
func (l *layers) hold(c entry, pass flowPass) {
	l.in = 1 << pass
	if pass == passFloats {
		l.floats = append(l.floats, c)
		return
	}
	l.flow = append(l.flow, c)
	l.passes = append(l.passes, l.in)
}

// inSlab draws part, a slab that holds own, in a chunk of its own; drawn
// again whole in a frame watching no chunks, a plain part of the frame.
func (p *painter) inSlab(part livePart, own *layers) {
	if p.live == nil {
		p.flowPass(part.slab.pass, own, part.alpha)
		return
	}

	part.reach = own.starts(part.e.at.Y)
	at := p.slabGap(part)
	p.flowPass(part.slab.pass, own, part.alpha)
	p.endSlabGap(at)
}

// slab draws again the slab part is, as paint drew it: e's flow collected
// again, its boxes drawn in a chunk of its own in part's place.
func (p *painter) slab(part livePart) {
	e := part.e
	l, hoisted := newLayers(), newLayers()
	defer l.free()
	defer hoisted.free()
	if part.pseudo {
		p.collect(e, l, hoisted)
	} else {
		p.collect(e, l, l)
	}
	l.sortPasses()
	for key, own := range l.slabs(part.slab.pass, e.at.Y) {
		if key == part.slab {
			p.inSlab(part, own)
			return
		}
	}
	// nothing of it is left: the slab is there, and empty
	p.inSlab(part, l.nothing())
}

// slabGap begins the chunk of a slab, part, under the state a replay of it begins in: the
// clips of the element its flow is of.
func (p *painter) slabGap(part livePart) int {
	p.use(part.e.clip)
	part.xf = p.unshifted(p.s.Transform())
	at := p.live.add(chunk{from: p.mark(), part: part, moved: p.shift})
	p.live.open = append(p.live.open, at)
	p.live.scale = p.scale

	return at
}

// endSlabGap ends the chunk of the slab begun at.
func (p *painter) endSlabGap(at int) {
	l := p.live
	l.open = l.open[:len(l.open)-1]
	k := &l.nodes[at]
	k.to = p.mark()
	k.chunk = true
	k.part.e.clip = l.keep(k.part.e.clip, p.shift)
	k.part.e.cut = l.keep(k.part.e.cut, p.shift)
	l.noteFrame(p)
}

// flowLayer is where a box's drawing lies among the layers of the
// stacking context round it.
type flowLayer uint8

const (
	// layerFlow is a box of the flow, drawn in its slab by its own top.
	layerFlow flowLayer = iota
	// layerWhole is a float or an atomic inline box, drawn whole in the
	// slab its top lies in, all it holds with it.
	layerWhole
	// layerPositioned is a positioned box or a stacking context, drawn
	// among the context's own layers, outside every slab.
	layerPositioned
	// layerTop is a box drawn by the page, in its top layer: a frame
	// holding a change of one paints whole.
	layerTop
)

// layerOf is the layer of a's drawing, as sortChild lays it.
func layerOf(a *box.Box) flowLayer {
	if a.Discarded || isBackdrop(a) {
		return layerTop
	}
	if a.Kind != box.Element {
		return layerFlow
	}
	st := shown(a)
	if a.Node != nil && (a.Node.Behaviour() == dom.OpensModal || dom.StateOf(a.Node).Has(dom.PopoverOpen)) ||
		st.InTopLayer() {
		return layerTop
	}
	how, _ := placedAlone(a, st)
	switch {
	case how == standsWhole, how == standsInPlace:
		return layerPositioned
	case how == standsFloating, atomicInline(st):
		return layerWhole
	case a.Parent != nil && a.Parent.Kind == box.Element && holdsItems(shown(a.Parent)):
		return layerWhole
	}

	return layerFlow
}

// mark marks the chunks that own b's drawing, for FillGap to draw again:
// the slabs of the flow b was drawn in that reach what draws b whole, b
// itself or the float or atomic box round it, else the chunk of the
// nearest stacking context round b, b's own included. It reports false
// where no chunk owns it: b lies in the page itself, in its top layer, or
// its drawing is loose, bounded by nothing.
func (l *LiveSet) mark(b *box.Box) bool {
	root, positioned := b, false
	for a := b; a != nil; a = a.Parent {
		if slabs, ok := l.slabsOf[a]; ok && a != b && !positioned {
			return l.markSlabs(slabs, root, b)
		}
		if i, ok := l.byBox[a]; ok {
			k := &l.nodes[i]
			if k.outside != standingOf(k.part.e.b) {
				return false
			}
			k.rebuild = true

			return true
		}
		switch layerOf(a) {
		case layerTop:
			return false
		case layerPositioned:
			positioned = true
		case layerWhole:
			if !positioned {
				root = a
			}
		case layerFlow:
		}
	}

	return false
}

// markSlabs marks the slabs among slabs that root, drawn whole in one of
// them with all it holds, reaches: those with a box that starts in root's
// border box or ink, in every pass. It reports false where
// changed, the box of the change, is drawn in a pass no slab there is of, as
// one that comes to an outline: only a whole paint makes it.
func (l *LiveSet) markSlabs(slabs []int, root, changed *box.Box) bool {
	if root.Loose {
		return false
	}

	down := At(root, l.scale).Y - At(l.nodes[slabs[0]].part.e.b, l.scale).Y
	own := reach{
		top:    down + min(0, root.Ink.Y),
		bottom: down + max(root.Size.Y, root.Ink.Y+root.Ink.H),
	}
	drawn := uint8(0)
	for _, i := range slabs {
		if k := &l.nodes[i]; k.part.reach.startsIn(own) {
			k.rebuild = true
			drawn |= 1 << k.part.slab.pass
		}
	}
	if root != changed || drawn == 0 || layerOf(root) == layerWhole {
		return true
	}

	return entry{b: root}.passes()&^drawn == 0
}
