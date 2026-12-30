package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// hidesBelow reports whether the element n, of style st, shows nothing of what it holds,
// which then has no style (unstyleBelow). st has the element's animations and transitions of
// display in it.
func hidesBelow(n *dom.Node, st *computed.Computed) bool {
	return st != nil && (st.Display == computed.DisplayNone || dom.Covers(n))
}

// hide settles n, whose style hides what it holds: that has no style, already so where
// nothing in it changed since n was last styled (settled).
func (r *restyler) hide(n *dom.Node, data *dom.Pipeline, settled bool) {
	if !settled {
		r.unstyleBelow(n)
		forgetChildren(data)
	}
	data.Changed = data.Changed[:0]
	dom.ClearBelow(n)
}

// stylesAnew reports whether what n holds is to be styled again whatever changed in it: n
// hid it until now (hid), or answers otherwise to what its children asked of it.
func stylesAnew(n *dom.Node, hid bool, dirty dom.Dirty, force bool) bool {
	return hid || turnedBelow(n, dirty, force)
}

// unstyleBelow takes from all that n draws its style, and the notes of its changes: once n
// shows again it is styled as if it were new. What has none already is passed over. An
// element never drawn, or one that covers what it holds, may hold some that were drawn, until
// they were moved into it.
func (r *restyler) unstyleBelow(n *dom.Node) {
	covers := dom.Covers(n)
	for c := range dom.ChildrenOf(n) {
		if covers || dom.Undrawn(c) {
			r.unstyle(c)
		}
	}
	for k := range dom.Drawn(n) {
		r.unstyle(k)
	}
	for _, c := range dom.Carried(n) {
		r.unstyle(c)
	}
}

// dropGone takes their style from the elements that left the one of data, unless they stand
// elsewhere in a page, this one or another, which styles them anew.
func (r *restyler) dropGone(data *dom.Pipeline) {
	for _, n := range data.TakeGone() {
		if r.inPage(n) {
			continue
		}

		r.unstyle(n)
		dom.PutInAgain(n)
	}
}

func (r *restyler) unstyle(n *dom.Node) {
	data := dom.Data(n)
	r.dropGone(data)
	settled := data.Style == nil && data.Dirty == 0 && len(data.Changed) == 0
	if settled {
		return
	}

	if !n.IsText() {
		r.unstyleBelow(n)
		r.forget(n, data)
	}
	data.Style, data.Shown = nil, nil
	data.StyledState = dom.StateOf(n)
	data.Changed = data.Changed[:0]
	data.SettleGone()
	data.Dirty = 0
	dom.ClearBelow(n)
}

// forget drops what styling the element n kept beside its style.
func (r *restyler) forget(n *dom.Node, data *dom.Pipeline) {
	data.Before, data.After = nil, nil
	data.SetBackdrop(nil)
	data.SetMarker(nil)
	data.SetMarkerNode(nil)
	data.SetMarkerText("")
	data.SetHasMarkerText(false)
	data.SetHasAnswers(nil)
	forgetChildren(data)
	data.SetStyledDir("")
	data.SetBarsShown(nil)
	data.SetBarsOwn(nil)
	data.SetBarsStale(computed.BarStale{})
	r.sayOf(n, 0, "")
	if dom.TagOf(n) == dom.Svg {
		forgetCopies(n)
	}
	r.env.forget(n)
	if r.hid != nil {
		r.hid(n)
	}
}

// forgetChildren drops what an element kept of what its children asked or read of it.
func forgetChildren(data *dom.Pipeline) {
	data.SetAskedBelow(nil)
	data.SetInheritedBelow(nil)
}

// forget drops n from the elements to restyle once what their style read changes, and what
// is known of it as a container.
func (m *measures) forget(n *dom.Node) {
	delete(m.viewportReaders, n)
	delete(m.containers, n)
	delete(m.requery, n)
	delete(m.sizes, n)
	delete(m.scroll, n)
	delete(m.read, n)
}

// hid ends the transitions and the animations of n, which shows nothing any more. Those a
// script gave it go on, and show once it does.
func (t *Transitions) hid(n *dom.Node) {
	if a := t.nodes[n]; a != nil {
		t.cancelAll(n, a)
		delete(t.nodes, n)
	}

	a := t.anims[n]
	if a == nil {
		return
	}
	t.cancel(n, a.list)
	a.list, a.paints, a.over, a.stacks = nil, nil, nil, false
	if len(a.scripted) == 0 {
		delete(t.anims, n)
	}
}

// aside are the styles worked out for a program that asks for one under an element that
// hides what it holds. They hold until the tree or what t holds changes, and are never
// left on a node: nothing would restyle it.
type aside struct {
	at     [2]uint64
	env    measures
	styles map[*dom.Node]*computed.Computed
	// lending is set while a question is answered, the styles on their nodes.
	lending bool
}

// hidingAbove is the element with a style nearest above n when nothing shows between them:
// it hides what it holds, or n or one of those between is never drawn. It is nil where n
// has a style or is not in what t styled.
func (t *Transitions) hidingAbove(n *dom.Node) *dom.Node {
	if dom.Data(n).Style != nil {
		return nil
	}

	undrawn := dom.Undrawn(n)
	for p := dom.ParentOf(n); p != nil; p = dom.ParentOf(p) {
		if st := dom.Data(p).Style; st != nil {
			if (undrawn || hidesBelow(p, st)) && t.attached(p) {
				return p
			}

			return nil
		}
		undrawn = undrawn || dom.Undrawn(p)
	}

	return nil
}

// placing calls ask with a style on n and on each element between it and the one that hides
// them, and takes them off again. It calls ask alone where n has a style of its own.
func (t *Transitions) placing(n *dom.Node, ask func()) {
	hiding := t.hidingAbove(n)
	if hiding == nil {
		ask()

		return
	}

	if at := [2]uint64{dom.Changes(), t.changes}; t.aside.styles == nil || t.aside.at != at {
		env := t.env
		env.viewportReaders, env.read, env.containers = nil, nil, nil
		t.aside = aside{at: at, env: env, styles: map[*dom.Node]*computed.Computed{}}
	}

	var path []*dom.Node
	for k := n; k != hiding; k = dom.ParentOf(k) {
		path = append(path, k)
	}
	t.aside.lending = true
	defer func() {
		t.aside.lending = false
		for _, k := range path {
			dom.Data(k).Style = nil
			forgetChildren(dom.Data(k))
		}
		// The first of the path asked the element that hides it.
		forgetChildren(dom.Data(hiding))
	}()
	for i := len(path) - 1; i >= 0; i-- {
		t.placeOne(path[i])
	}

	ask()
}

// placeOne puts on n the style it would have, its parent having one.
func (t *Transitions) placeOne(n *dom.Node) {
	st := t.aside.styles[n]
	if st == nil {
		// Nothing kept: what is read here is noted aside, and an element shown
		// later that found the values kept would not note it for the document.
		st = t.probeWith(n, nil, probing{off: t.off, env: &t.aside.env})
		t.aside.styles[n] = st
	}
	dom.Data(n).Style = st
}
