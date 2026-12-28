package paint

import (
	"math"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// slabHeight is the height, in points, of the bands a flow is cut into
// (decision 0286): each band's boxes are a slab, a chunk kept by reference,
// so a change inside a long flow draws again the slabs it lies in and the
// rest is drawn by reference. A third of a screen or so: a hover draws a
// few hundred boxes again, not a page's thousands.
const slabHeight = 256

// slabBand is the band of a slab: the boxes of the flow whose top lies in
// [lo, hi) down from that of the element the flow is of, floats among them,
// are drawn in it. So a slab keeps its boxes when the page scrolls.
type slabBand struct{ lo, hi float32 }

func bandAt(k int) slabBand {
	return slabBand{lo: float32(k) * slabHeight, hi: float32(k+1) * slabHeight}
}

func bandOf(y float32) int { return int(math.Floor(float64(y / slabHeight))) }

func (b slabBand) holds(down float32) bool { return down >= b.lo && down < b.hi }

// meets reports whether a box reaching from top to bottom can have a box
// of the band under it.
func (b slabBand) meets(top, bottom float32) bool { return b.lo <= bottom && top < b.hi }

// slabbed reports whether e's flow is cut into slabs, and the first and
// last bands its boxes' tops fall in: a composed paint outside every
// picture and every moving context, of an element taller than a band
// that draws no marks of its own and no collapsed borders over its flow.
// The element's height decides, not the boxes in view, so that a paint
// skipping the boxes out of view draws what shows in the order a paint
// walking every box does.
func (p *painter) slabbed(e entry, l *layers) (int, int, bool) {
	if p.live == nil || !p.live.composed || p.probing || p.pictures > 0 || p.live.moves() {
		return 0, 0, false
	}
	if e.b.Kind != box.Element || e.b.Size.Y <= slabHeight || marked(e.b) || e.b.Collapsed != nil {
		return 0, 0, false
	}
	first, last := math.MaxInt, math.MinInt
	for _, held := range [][]entry{l.flow, l.floats} {
		for _, c := range held {
			band := bandOf(c.at.Y - e.at.Y)
			first, last = min(first, band), max(last, band)
		}
	}

	return first, last, true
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

// inSlabs draws e's flow in slabs, the bands first to last in turn, each
// its boxes in the flow's passes, in a chunk of its own; a band with no
// box is no slab.
func (p *painter) inSlabs(e entry, l *layers, first, last int, alpha float32, pseudo bool) {
	for k := first; k <= last; k++ {
		band := bandAt(k)
		own := inBand(l, band, e.at.Y)
		if len(own.flow)+len(own.floats) > 0 {
			p.inSlab(e, own, band, alpha, pseudo)
		}
		own.free()
	}
}

// inBand is the boxes and floats of l whose top lies in band, of a flow whose own top is at
// top.
func inBand(l *layers, band slabBand, top float32) *layers {
	own := newLayers()
	for _, c := range l.flow {
		if band.holds(c.at.Y - top) {
			own.flow = append(own.flow, c)
		}
	}
	for _, c := range l.floats {
		if band.holds(c.at.Y - top) {
			own.floats = append(own.floats, c)
		}
	}
	return own
}

// inSlab draws the slab of e's flow in band, own its boxes, in a chunk of
// its own; drawn again whole in a frame watching no chunks, a plain part
// of the frame.
func (p *painter) inSlab(e entry, own *layers, band slabBand, alpha float32, pseudo bool) {
	if p.live == nil {
		p.flowPasses(e, own, alpha, false)
		return
	}
	at := p.slabGap(e, alpha, pseudo, band)
	p.flowPasses(e, own, alpha, false)
	p.endSlabGap(at)
}

// slab draws again the slab part is, as paint drew it: e's flow collected
// again, its band's boxes drawn in a chunk of its own in part's place.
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
	own := inBand(l, part.band, e.at.Y)
	defer own.free()

	p.inSlab(e, own, part.band, part.alpha, part.pseudo)
}

// slabGap begins the chunk of a slab of e's flow, in alpha, pseudo as e's
// context is, under the state a replay of it begins in: e's own clips.
func (p *painter) slabGap(e entry, alpha float32, pseudo bool, band slabBand) int {
	p.use(e.clip)
	part := livePart{kind: liveSlab, e: e, xf: p.unshifted(p.s.Transform()), alpha: alpha, pseudo: pseudo, band: band}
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
			return l.markSlabs(slabs, root)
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
// them with all it holds, reaches: those whose band meets root's border
// box and ink.
func (l *LiveSet) markSlabs(slabs []int, root *box.Box) bool {
	if root.Loose {
		return false
	}
	down := At(root, l.scale).Y - At(l.nodes[slabs[0]].part.e.b, l.scale).Y
	top := down + min(0, root.Ink.Y)
	bottom := down + max(root.Size.Y, root.Ink.Y+root.Ink.H)
	for _, i := range slabs {
		if l.nodes[i].part.band.meets(top, bottom) {
			l.nodes[i].rebuild = true
		}
	}

	return true
}
