package ui

import (
	"github.com/lantervale/ember/internal/wm"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/world"
)

// owner is where d draws, and whether d owns that window's input while
// a modal dialog of its is open (decision 0053). Hidden, d owns nothing
// (wm drops it); shown again with the modal still open, it owns again.
type owner struct {
	w        *world.World
	win      *platform.Window
	e        wm.Entity
	owning   bool
	keysLeft bool
}

// drawnBy notes where d draws: the entity being drawn is d, or the
// element hosting it.
func (d *Document) drawnBy(c *twod.Canvas) {
	w, win, e := c.World(), c.Window(), c.Drawing()
	if w == nil || win == nil || e == nil {
		return
	}
	if d.owner.owning && (d.owner.win != win || d.owner.e != e) {
		d.release()
	}
	d.owner.w, d.owner.win, d.owner.e = w, win, e
	d.own()
}

// own owns or releases d's window as its modals open and close. While
// the top modal is one its caller closes, d leaves the window's keys to
// the program, which hands them to the page's scripts.
func (d *Document) own() {
	o := &d.owner
	if o.w == nil {
		return
	}
	modal := len(d.modals) > 0
	keysLeft := modal && d.callerCloses(d.modals[len(d.modals)-1])
	switch {
	case modal && (!wm.Owns(o.w, o.win, o.e) || keysLeft != o.keysLeft):
		d.ownWindow(keysLeft)
	case !modal && o.owning:
		d.release()
	}
}

func (d *Document) ownWindow(keysLeft bool) {
	o := &d.owner
	if keysLeft {
		wm.OwnSparingKeys(o.w, o.win, o.e)
	} else {
		wm.Own(o.w, o.win, o.e)
	}
	o.owning = true
	o.keysLeft = keysLeft
}

// callerCloses reports whether the dialog n was shown modal for its
// caller to close.
func (d *Document) callerCloses(n *Node) bool {
	m, ok := d.machine(n).(*control.Dialog)
	return ok && m.CallerCloses
}

func (d *Document) release() {
	wm.Release(d.owner.w, d.owner.win, d.owner.e)
	wm.Uncover(d.owner.w, d.owner.win, d.owner.e)
	d.owner.owning = false
}

// cover says d covers its window under the pointer this frame, over what
// was drawn before it (decision 0055): one of its elements is there.
func (d *Document) cover(c *twod.Canvas) {
	if w, win, e := c.World(), c.Window(), c.Drawing(); w != nil && win != nil && e != nil {
		wm.Cover(w, win, e)
	}
}

// takes reports whether d takes its window's input: nothing owns the
// window, or d does (decision 0053). Before d is drawn anywhere, it does.
func (d *Document) takes() bool {
	o := &d.owner
	return o.w == nil || wm.Takes(o.w, o.win, o.e)
}
