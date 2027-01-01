package layout

import (
	"math/bits"

	"github.com/lantervale/ember/internal/memsize"
	"github.com/lantervale/ember/ui/internal/box"
)

// keptForNext tells what r keeps (box.Kept): the nodes, with their paragraphs taken apart for lines, not
// the boxes, which are the page's.
type keptForNext struct {
	r *Retained
}

// Held is what r keeps since its last layout, which alone changes it: it is summed at the first call
// after one. A program may ask on the frame, and of many pages at rest.
func (k keptForNext) Held() box.Held {
	if k.r.heldAt != k.r.gen {
		k.r.held, k.r.heldAt = k.r.sum(), k.r.gen
	}

	return k.r.held
}

// sum goes through all the nodes.
func (r *Retained) sum() box.Held {
	held := box.Held{
		Elements: len(r.nodes),
		Bytes:    memsize.Map(r.nodes),
	}
	for _, n := range r.nodes {
		held.Bytes += n.keptBytes()
	}

	return held
}

// keptBytes is the bytes of n, and of the nodes it holds that are no element's, which Retained lists
// by no key.
func (n *node) keptBytes() int {
	bytes := memsize.Struct(n) + n.cache.keptBytes() + n.inline.keptBytes()

	bytes += memsize.Slice(n.kids) + memsize.Slice(n.children) + memsize.Slice(n.contents)
	bytes += memsize.Slice(n.items) + memsize.Slice(n.itemRefs)
	bytes += memsize.Slice(n.hoisted) + memsize.Slice(n.pendingOOF) + memsize.Slice(n.cuts)
	bytes += memsize.Slice(n.liveBelow) + memsize.Slice(n.rememberedBelow)
	bytes += memsize.Struct(n.grid) + memsize.Struct(n.row) + memsize.Struct(n.columns)
	bytes += n.shared.keptBytes()

	for _, k := range n.kids {
		bytes += k.unlistedBytes()
	}

	return bytes
}

func (n *node) unlistedBytes() int {
	if n.box.Node != nil {
		return 0
	}

	return n.keptBytes()
}

func (c *cache) keptBytes() int {
	bytes := memsize.Slice(c.measures) + memsize.Struct(c.probe)
	if c.finalSeen != nil {
		bytes += memsize.Struct(c.finalSeen) + memsize.Slice(c.finalSeen.segments)
	}

	return bytes
}

func (g *borderGrid) keptBytes() int {
	if g == nil {
		return 0
	}

	bytes := memsize.Struct(g) + memsize.Slice(g.v) + memsize.Slice(g.h)
	for _, edges := range g.v {
		bytes += memsize.Slice(edges)
	}
	for _, edges := range g.h {
		bytes += memsize.Slice(edges)
	}

	return bytes
}

func (c *inlineContent) keptBytes() int {
	if c == nil {
		return 0
	}

	bytes := memsize.Struct(c) + c.parts.keptBytes()
	bytes += piecesBytes(c.pieces) + piecesBytes(c.firstPieces)
	bytes += memsize.Slice(c.runs) + memsize.Slice(c.spans) + memsize.Slice(c.splits)
	bytes += memsize.Slice(c.broken) + memsize.Slice(c.unbroken) + memsize.Slice(c.lineBoxes)
	bytes += memsize.Slice(c.anchors) + memsize.Slice(c.meetings) + memsize.Slice(c.lineFloats) +
		memsize.Slice(c.rows)
	bytes += memsize.Slice(c.pending) + memsize.Slice(c.bases)
	bytes += memsize.Map(c.ties) + memsize.Map(c.metrics) + memsize.Map(c.oofs) + memsize.Map(c.isolated)

	for _, r := range c.runs {
		bytes += memsize.Struct(r) + memsize.Struct(r.atomic)
		if r.atomic != nil {
			bytes += r.atomic.node.unlistedBytes()
		}
	}
	for _, s := range c.spans {
		bytes += memsize.Struct(s) + memsize.Slice(s.runs)
	}
	for _, s := range c.splits {
		bytes += memsize.Slice(s.carets)
	}

	return bytes
}

func piecesBytes(pieces []piece) int {
	bytes := memsize.Slice(pieces)
	for i := range pieces {
		p := &pieces[i]
		bytes += p.textBytes() + memsize.Slice(p.room)
		if p.han != nil {
			bytes += memsize.Struct(p.han) + memsize.Slice(p.han.chars)
		}
	}

	return bytes
}

// textBytes is the bytes of the text of p, which cutRun writes for each word and each space on its
// own, in room that doubles. The graphemes of a split word share that of the word.
func (p *piece) textBytes() int {
	if p.split != 0 || p.text == "" {
		return len(p.text)
	}

	const least = 8

	return max(least, 1<<bits.Len(uint(len(p.text)-1)))
}

func (p *spanParts) keptBytes() int {
	bytes := memsize.Slice(p.rects) + memsize.Slice(p.seen) + memsize.Slice(p.hidden) + memsize.Slice(p.at)
	bytes += memsize.Slice(p.runRects) + memsize.Slice(p.runSeen)
	bytes += memsize.Slice(p.opens) + memsize.Slice(p.byOpen) + memsize.Slice(p.active)

	bytes += memsize.Slice(p.lines)
	for _, of := range p.lines[:cap(p.lines)] {
		bytes += memsize.Slice(of)
	}

	return bytes
}
