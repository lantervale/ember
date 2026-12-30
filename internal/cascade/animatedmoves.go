package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A change that an animation makes starts no transition, as in Chrome: not as it begins, goes
// on, ends or is taken away. A transition that ran before it goes on under it.

// moved names what an animation moves: the longhand at index of longhands, or custom.
type moved struct {
	index  int
	custom string
}

// changesOf reports whether what n shows of m is, or was until now, an animation's.
func (t *Transitions) changesOf(n *dom.Node, m moved) bool {
	if a := t.anims[n]; a != nil && slices.Contains(a.moves, m) {
		return true
	}

	return slices.Contains(t.stopped[n], m)
}

// leaves reports whether next leaves the transition r of m as it is, nil for none: where the
// change is an animation's, and after that for as long as next has the value that came under it,
// which same asks of a style. r goes on to where it went then, as in Chrome.
func (t *Transitions) leaves(
	n *dom.Node,
	m moved,
	r *run,
	next *computed.Computed,
	same func(*computed.Computed) bool,
) bool {
	passed := r != nil && r.passed != nil && same(r.passed)
	if !t.changesOf(n, m) {
		return passed
	}
	if r != nil && !passed {
		r.passed = next.Clone()
	}

	return true
}

// noteMoves notes what the animations a of n move now, by over and a's paints: what they moved
// before and no more has stopped, and a transition that began with them, in the same Compute, is
// none.
func (t *Transitions) noteMoves(n *dom.Node, a *nodeAnims, over []override) {
	now := a.before[:0]
	for _, o := range over {
		if o.does == 0 {
			now = append(now, moved{index: o.index, custom: o.custom})
		}
	}
	for _, p := range a.paints {
		now = append(now, moved{index: p.index})
	}
	a.before, a.moves = a.moves, now
	if slices.Equal(a.before, now) {
		return
	}

	for _, m := range a.before {
		// what is only painted is shown anew by the same Step, with no style to compare
		paintedInStep := !t.settling && m.custom == "" && longhands[m.index].prop.anim.kind == painted
		if !paintedInStep && !slices.Contains(now, m) {
			t.stop(n, m)
		}
	}
	if !t.settling {
		return
	}
	for _, m := range now {
		if !slices.Contains(a.before, m) {
			t.withdraw(n, m)
		}
	}
}

func (t *Transitions) stop(n *dom.Node, m moved) {
	if t.stopped == nil {
		t.stopped = map[*dom.Node][]moved{}
	}
	t.stopped[n] = append(t.stopped[n], m)
}

// withdraw takes back the transition of m that began in this Compute, and what was told of it.
func (t *Transitions) withdraw(n *dom.Node, m moved) {
	a := t.nodes[n]
	if a == nil {
		return
	}
	if m.custom != "" {
		if r := a.customs[m.custom]; r != nil && r.pass == t.pass {
			delete(a.customs, m.custom)
		}

		return
	}

	r := a.runs[m.index]
	if r == nil || r.pass != t.pass {
		return
	}
	delete(a.runs, m.index)
	name := longhands[m.index].name
	t.told = slices.DeleteFunc(t.told, func(e TransitionEvent) bool {
		return e.Node == n && e.Property == name && e.Kind == TransitionRun
	})
}
