package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// RunningAnimation is an animation that an element's style gives it, and how
// far it is: seconds, its delay included.
type RunningAnimation struct {
	computed.Animation

	Elapsed float32
}

// AnimationsOf are the animations n's style gives it, in its order.
func (t *Transitions) AnimationsOf(n *dom.Node) []RunningAnimation {
	a := t.anims[n]
	if a == nil {
		return nil
	}

	out := make([]RunningAnimation, 0, len(a.list))
	for _, an := range a.listed() {
		out = append(out, RunningAnimation{Animation: an.Animation, Elapsed: an.elapsed})
	}

	return out
}

// listed are a's CSS animations but those a program removed.
func (a *nodeAnims) listed() []*animation {
	listed := make([]*animation, 0, len(a.list))
	for _, an := range a.list {
		if !an.removed {
			listed = append(listed, an)
		}
	}

	return listed
}

// Take hands the time of the i-th of AnimationsOf to a program: only Seek moves
// it from then on. It is nil where n has none there.
func (t *Transitions) Take(n *dom.Node, i int) *Scripted {
	a := t.anims[n]
	if a == nil || i < 0 || i >= len(a.listed()) {
		return nil
	}

	t.touch()
	an := a.listed()[i]
	an.taken, an.atEnd = true, false

	return &Scripted{t: t, n: n, an: an}
}
