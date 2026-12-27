package layout

import "github.com/lantervale/ember/internal/computed"

// blockSteps is what a block's layout noted of each of its in-flow children, for a kept
// layout to place a still child again without laying it out: where the loop of
// blockChildren stood before the child and where the child left it, each from the
// height committed before the child, with the child's place and what it added. A block
// records them when it is plain: laid out for good, no clamp, and no float in its
// formatting context so far; a child is replayed when it is still, the block's frame
// the same and the loop stands as it stood then, but for the height before it.
type blockSteps struct {
	frame blockFrame
	steps []blockStep
	// finals are the places of the children replayed in this layout, one for each
	// step, which the step's own stays apart from.
	finals []placed
}

// blockFrame is what a block's children are all placed in: the same frame makes the same
// steps.
type blockFrame struct {
	outerW, percentH, insetL  float32
	rInset, rBorder, rPadding rect
	st                        *computed.Computed
	ownCollapse               [2]bool
	scroll                    bool
}

// same reports whether f and o are one frame: a height that is none in both is the same.
func (f blockFrame) same(o blockFrame) bool {
	return sameHeight(f.outerW, o.outerW) && sameHeight(f.percentH, o.percentH) && f.insetL == o.insetL &&
		f.rInset == o.rInset && f.rBorder == o.rBorder && f.rPadding == o.rPadding &&
		f.st == o.st && f.ownCollapse == o.ownCollapse && f.scroll == o.scroll
}

// sameHeight reports two lengths equal, none and none included.
func sameHeight(a, b float32) bool { return a == b || !some(a) && !some(b) }

// blockCursor is where blockChildren stands between two children: the heights from the
// committed one, which a replay shifts by.
type blockCursor struct {
	committed, yForAbsolute                            float32
	active, firstTop                                   marginSet
	collapsingWithFirst, hasActive, activeHasClearance bool
	firstBaseline, lastBaseline                        float32
	ctxY                                               float32
}

// relative is c from the height committed at c0: each height less it, none and infinity
// kept.
func (c blockCursor) relative(c0 float32) blockCursor {
	c.committed = rel(c.committed, c0)
	c.yForAbsolute = rel(c.yForAbsolute, c0)
	c.firstBaseline = rel(c.firstBaseline, c0)
	c.lastBaseline = rel(c.lastBaseline, c0)

	return c
}

// shifted is the cursor relative at c0 placed at height c1, ctxY apart, which moves by
// its own delta.
func (c blockCursor) shifted(c1, ctxY float32) blockCursor {
	c.committed = rel(c.committed, -c1)
	c.yForAbsolute = rel(c.yForAbsolute, -c1)
	c.firstBaseline = rel(c.firstBaseline, -c1)
	c.lastBaseline = rel(c.lastBaseline, -c1)
	c.ctxY += ctxY

	return c
}

// rel is v less c0 when v is a height: none and the infinities stand.
func rel(v, c0 float32) float32 {
	if !some(v) || v == negInf || v == -negInf {
		return v
	}

	return v - c0
}

// sameEntry reports whether the loop stands before a child as it stood when the step was
// recorded, the heights set aside: the margins waiting, the collapse flags, whether a
// baseline is set.
func (c blockCursor) sameEntry(o blockCursor) bool {
	return c.active == o.active && c.firstTop == o.firstTop &&
		c.collapsingWithFirst == o.collapsingWithFirst && c.hasActive == o.hasActive &&
		c.activeHasClearance == o.activeHasClearance &&
		some(c.firstBaseline) == some(o.firstBaseline) && some(c.lastBaseline) == some(o.lastBaseline)
}

// blockStep is one child's step: the node, its style then, the entry and the exit
// relative to the entry's committed height, and the child's own results.
type blockStep struct {
	node  *node
	st    *computed.Computed
	valid bool
	// through is a child whose margins collapse through: the loop went on without
	// committing it.
	through     bool
	enter, exit blockCursor
	final       placed
	static      point
	// inset is the child's relative offset, which its overflow contribution leaves out.
	inset    point
	baseline float32
	oof      []oofCandidate
	// seen is what the child's layout could see of the formatting context's floats,
	// entering it at top from the committed height with insets in the block's, and
	// reaching reach (stepSeen): the step replays among the same.
	seen   *floatsSeen
	reach  float32
	top    float32
	insets [2]float32
	// above is how high the child's layout reached, from the committed height at its
	// entry: a replayed child lowers its block's reach as far as it did when laid out.
	above float32
}

// begin readies the steps of a block of n children in frame f for one layout: the kept
// ones replay when the frame is the same, and none when it changed.
func (s *blockSteps) begin(f blockFrame, n int) {
	if !s.frame.same(f) {
		s.frame = f
		for i := range s.steps {
			s.steps[i].valid = false
		}
	}
	if cap(s.steps) < n {
		grown := make([]blockStep, n)
		copy(grown, s.steps)
		s.steps = grown
		s.finals = make([]placed, n)
	}
	s.steps = s.steps[:n]
	s.finals = s.finals[:n]
}

// replay places the ith child again from its step when it can: the block plain so far (no
// float placed, none waiting), the child still, in the block's formatting context with
// nothing to clear, its step valid and recorded from the same entry, among the same
// floats as its layout could see. It returns the cursor the child left, at this layout's
// height.
func (s *blockSteps) replay(i int, it *blockItem, enter blockCursor, gen uint32, plain bool,
	ctx *blockContext) (blockCursor, bool) {
	if s == nil || !plain || i >= len(s.steps) {
		return blockCursor{}, false
	}
	step := &s.steps[i]
	k := it.node
	still := k.touched != gen && !k.fresh
	if !step.valid || step.node != k || step.st != k.st || !still {
		return blockCursor{}, false
	}
	if !it.inSameBFC || it.clear != computed.ClearNone || it.legend {
		return blockCursor{}, false
	}
	if !enter.relative(enter.committed).sameEntry(step.enter) {
		return blockCursor{}, false
	}
	if ctx.hasFloats() || step.seen != nil {
		var entry blockContext
		ctx.sub(&entry, enter.committed+step.top, step.insets)
		if !step.seen.same(stepSeen(ctx, true, entry, output{reach: step.reach})) {
			return blockCursor{}, false
		}
	}
	dy := enter.committed
	s.finals[i] = step.final
	s.finals[i].location.y += dy
	it.final = &s.finals[i]
	it.staticPosition = point{step.static.x, step.static.y + dy}
	it.baseline = step.baseline
	it.collapsesThrough = step.through
	it.oof = step.oof
	k.discarded = false

	return step.exit.shifted(dy, enter.ctxY), true
}

// inset is the ith child's relative offset, as recorded.
func (s *blockSteps) inset(i int) point { return s.steps[i].inset }

// record notes the ith child's step: the loop's entry and exit, the child's place and
// its relative offset, each height from the one committed at the entry, and the floats
// its layout could see from reach.
func (s *blockSteps) record(i int, it *blockItem, enter, exit blockCursor, inset point, through bool,
	seen *floatsSeen, reach, top float32, insets [2]float32) {
	if s == nil || i >= len(s.steps) || it.final == nil {
		return
	}
	c0 := enter.committed
	final := *it.final
	final.location.y -= c0
	s.steps[i] = blockStep{
		node:     it.node,
		st:       it.node.st,
		valid:    true,
		through:  through,
		enter:    enter.relative(c0),
		exit:     exit.relative(c0),
		final:    final,
		static:   point{it.staticPosition.x, it.staticPosition.y - c0},
		inset:    inset,
		baseline: it.baseline,
		oof:      it.oof,
		seen:     seen,
		reach:    reach,
		top:      top,
		insets:   insets,
	}
	// ctxY is kept as the loop had it, its shift being its own
	s.steps[i].enter.ctxY = enter.ctxY
	s.steps[i].exit.ctxY = exit.ctxY - enter.ctxY
}
