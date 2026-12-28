package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// What only paints moves on Shown, frame by frame, and Style never has it. So an element
// that takes such a longhand from its parent by inherit, itself or in a keyframe, is shown
// with what the parent shows at that moment, and carries it to its own children, as a
// colour that moves is carried to those that inherit it.

// paintBits are the longhands that only paint and are not inherited by themselves, a bit
// each by their place in longhands: Computed.PaintInherited says by them which ones a style
// takes from the parent.
//
//nolint:gochecknoglobals // derived from the properties
var paintBits = func() map[int]uint16 {
	bits := map[int]uint16{}
	for i := range longhands {
		l := &longhands[i]
		if l.prop.anim.kind == painted && !l.inherited {
			bits[i] = 1 << len(bits)
		}
	}

	return bits
}()

// takesPaint notes that the element takes the longhand l from its parent by inherit.
func (x *ctx) takesPaint(l *longhand) {
	bit := paintBits[l.at]
	x.c.PaintInherited |= bit
	x.env.paintInherited |= bit
}

// paintsMoving are the longhands that only paint and move on n, or that it takes from
// an ancestor they move on.
func (t *Transitions) paintsMoving(n *dom.Node, a *nodeAnim) uint16 {
	moving := a.carried
	if an := t.anims[n]; an != nil {
		for _, p := range an.paints {
			moving |= paintBits[p.index]
		}
	}
	for i := range a.runs {
		moving |= paintBits[i]
	}

	return moving
}

// paintsTaken are those of the longhands moving on the parent of n that n takes from it, in
// its style or in the keyframes that move it now.
func (t *Transitions) paintsTaken(n *dom.Node, moving uint16) uint16 {
	taken := dom.Data(n).Style.PaintInherited
	if an := t.anims[n]; an != nil {
		for _, p := range an.paints {
			taken |= (p.from.PaintInherited | p.to.PaintInherited) & paintBits[p.index]
		}
	}

	return taken & moving
}

// carryPaints shows what moves on n on those drawn in it that take it, and on theirs. An
// element is shown again once what is above it is right, so it does not matter which of two
// moving ancestors comes first.
func (t *Transitions) carryPaints(n *dom.Node, moving uint16) {
	moving &= t.env.paintInherited
	if moving == 0 {
		return
	}

	for k := range dom.Drawn(n) {
		if k.IsText() || dom.Data(k).Style == nil {
			continue
		}
		taken := t.paintsTaken(k, moving)
		if taken == 0 {
			continue
		}

		a := t.nodes[k]
		if a == nil {
			a = &nodeAnim{runs: map[int]*run{}}
			t.nodes[k] = a
		}
		a.carried |= taken
		t.build(k, a)
		t.carryPaints(k, t.paintsMoving(k, a))
	}
}

// showCarried writes into a's shown style the longhands its element takes from above, the
// style the parent shows.
func (a *nodeAnim) showCarried(above *computed.Computed) {
	if a.carried == 0 {
		return
	}
	for i, bit := range paintBits {
		if a.carried&bit&a.shown.PaintInherited != 0 {
			longhands[i].prop.inherit(a.shown, above)
		}
	}
}

// under is p with the ends that inherit taken from above, the style the parent shows, where
// the longhand is one of those carried from it.
func (p paintValue) under(above *computed.Computed, carried uint16) paintValue {
	bit := paintBits[p.index]
	if carried&bit == 0 {
		return p
	}
	if p.from.PaintInherited&bit != 0 {
		p.from, p.ofFrom = above, nil
	}
	if p.to.PaintInherited&bit != 0 {
		p.to, p.ofTo = above, nil
	}

	return p
}
