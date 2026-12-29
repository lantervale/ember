package ui

import (
	"fmt"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// Closed is a dialog closed: by Close, or by Escape or the pad's east
// button while modal. Value is its return value, empty for Escape.
type Closed struct {
	Node  *Node
	Value string
}

// Show opens the dialog n, not modal: the page stays live around it. As
// HTML's show(), the focus moves to its element with autofocus, if any.
func (d *Document) Show(n *Node) {
	if m, ok := d.machine(n).(*control.Dialog); ok {
		m.Show()
		d.focusing = n
		d.sync(n, m)
	}
}

// ModalOption is an option of ShowModal.
type ModalOption struct {
	callerCloses bool
}

// CallerCloses leaves the dialog's closing to the caller, as a page's
// script holds it: Escape and the pad's east button reach the page as
// they do with no dialog open (BackPressed, or a focused field's OnKey),
// and the dialog closes only by Close or its open attribute removed.
func CallerCloses() ModalOption { return ModalOption{callerCloses: true} }

// ShowModal opens the dialog n modal, as HTML's showModal: above the
// page, which a backdrop covers and which takes neither the pointer nor
// the focus, the focus moving to the dialog's element with autofocus,
// else its first control, until it closes. A button with
// formmethod="dialog" closes it with its value, and Escape or the pad's
// east button with none, unless opts say CallerCloses.
func (d *Document) ShowModal(n *Node, opts ...ModalOption) {
	m, ok := d.machine(n).(*control.Dialog)
	if !ok {
		d.warn(fmt.Errorf("ui: ShowModal of a %s: only an html.Dialog, or an element given ui.Modal(), opens", nameOf(n)))
		return
	}
	if m.Open && m.Modal {
		return
	}
	if !d.inDocument(n) {
		d.warn(fmt.Errorf("ui: ShowModal of a %s that is in no page: append it first, to doc.Body() for one", nameOf(n)))
	}
	m.ShowModal()
	m.CallerCloses = false
	for _, o := range opts {
		m.CallerCloses = m.CallerCloses || o.callerCloses
	}
	d.modals = append(d.modals, n)
	d.own()
	d.focusing = n
	d.opening = true
	d.sync(n, m)
}

// Close closes the dialog n with value as its return value, emitting
// Closed; the focus goes back where it was before a modal opened.
func (d *Document) Close(n *Node, value string) {
	if m, ok := d.machine(n).(*control.Dialog); ok {
		d.fire(n, m.Close(value))
		d.closed(n, m)
	}
}

// Open reports whether the dialog or details n is open.
func (d *Document) Open(n *Node) bool {
	switch m := d.machine(n).(type) {
	case *control.Dialog:
		return m.Open
	case *control.Details:
		return m.Open
	}
	return false
}

// SetOpen opens or closes the details n, without events; it does nothing
// to anything else (a dialog opens by Show or ShowModal). Opened, one with a
// name closes the other of that name.
func (d *Document) SetOpen(n *Node, on bool) {
	if m, ok := d.machine(n).(*control.Details); ok {
		m.SetOpen(on)
		d.sync(n, m)
		d.hold(n)
	}
}

// toggle opens or closes the disclosure n is the first discloser of, if
// any: as in HTML, another one inside it opens and closes nothing.
func (d *Document) toggle(n *Node) {
	p := dom.ParentOf(n)
	m, ok := d.machine(p).(*control.Details)
	if !ok || dom.FirstDiscloser(p) != n {
		return
	}

	d.followOpen(p, m) // the program may have written open since the last frame
	toggled := m.Click()
	d.sync(p, m)
	other := d.hold(p)
	d.fire(p, toggled)
	d.tellShut(other)
}

// followOpen follows a change a page's script made to the open attribute
// of n since it was last synced: set, it opens the disclosure n, or the
// dialog n, not modal; removed, it closes n. A disclosure sends a Toggled,
// as HTML has it; a dialog sends no Closed.
func (d *Document) followOpen(n *Node, m any) {
	if fold, ok := m.(*control.Details); ok {
		toggled := fold.SetOpen(has(n, "open"))
		d.fire(n, toggled)
		d.noteOpen(n, fold.Open, toggled != 0)
		return
	}

	dialog, ok := m.(*control.Dialog)
	if !ok || has(n, "open") == dialog.Open {
		return
	}
	if !dialog.Open {
		d.Show(n)
		return
	}
	dialog.Open = false
	dialog.Modal = false
	d.closed(n, dialog)
}

// closed is the dialog n closed, by Close or Back: its focus trap ends.
func (d *Document) closed(n *Node, m *control.Dialog) {
	for i, x := range d.modals {
		if x == n {
			d.modals = append(d.modals[:i], d.modals[i+1:]...)
			d.focus.Release()
			d.own()
			break
		}
	}
	d.sync(n, m)
}

// scopeOf is the modal scope n is in: the place, from 1, of the innermost
// open modal dialog holding it, 0 for the page.
func (d *Document) scopeOf(n *Node) int {
	if len(d.modals) == 0 {
		return 0
	}
	for p := n; p != nil; p = dom.ParentOf(p) {
		if !opens(p) {
			continue
		}
		for i, m := range d.modals {
			if m == p {
				return i + 1
			}
		}
	}
	return 0
}

// trap moves the focus into the dialog just shown once its controls are
// among the targets, the frame after it opened, trapping it there when
// the dialog is modal: to its autofocus, else its first control, in a
// window past the lights of its bar (firstPastLights), else, modal, the
// dialog itself, as Chrome does: rung, as a script's focus is,
// but after a click focused something quietly. In an iframe, the page's
// focus moves to the frame, as Focus has it.
func (d *Document) trap() {
	n := d.focusing
	d.focusing = nil
	if n == nil || !d.Open(n) {
		return
	}
	shows := d.focus.Active() || d.focused() == nil
	d.askedOf()
	if s := d.scopeOf(n); s > 0 {
		d.targetScrollStops()
		d.focus.Trap(s)
	}
	if k := d.focused(); k != nil && holds(n, k) {
		d.focus.Set(k, shows)
	}
	var first *Node
	dom.Walk(n, func(n *Node) bool {
		if first == nil && takesAutofocus(n) {
			first = n
		}
		return first == nil
	})
	if first == nil && d.scopeOf(n) > 0 && isWindowLight(d.focused()) {
		first = d.firstPastLights(n)
	}
	if first != nil {
		d.focus.Set(first, shows)
	}
	if d.scopeOf(n) > 0 && !holds(n, d.focused()) {
		d.focus.Set(n, shows)
	}
}

// takesAutofocus reports an element with autofocus that can take the focus now: a dialog passes
// over one that cannot, as a browser's does.
func takesAutofocus(n *Node) bool {
	if n.IsText() || !has(n, "autofocus") {
		return false
	}
	_, can := focusable(n)

	return can && canHoldFocus(n)
}

// firstPastLights is where the focus goes as the modal window n opens: to its first field, else to
// its first control that is none of the lights of its bar. It is nil without one.
func (d *Document) firstPastLights(n *Node) *Node {
	var field, control *Node
	for _, target := range d.targets[d.flip] {
		c := target.Key
		if target.TabIndex < 0 || !holds(n, c) || isWindowLight(c) || d.scrollStop(c) {
			continue
		}
		if control == nil {
			control = c
		}
		if edits(c) || chooses(c) || checks(c) || slides(c) || d.isRadio(c) {
			field = c
			break
		}
	}
	if field != nil {
		return field
	}

	return control
}

// dialogClick is a click on n: a button with formmethod="dialog" closes
// its dialog with the button's value as the return value, as a dialog
// form's submit button does in HTML.
func (d *Document) dialogClick(n *Node) {
	if m, _ := n.Attr("formmethod"); m != "dialog" {
		return
	}
	for p := dom.ParentOf(n); p != nil; p = dom.ParentOf(p) {
		if opens(p) {
			v, _ := n.Attr("value")
			d.Close(p, v)
			return
		}
	}
}

// backFromModal closes the newest modal dialog on Back, reporting whether
// one took it.
func (d *Document) backFromModal() bool {
	if len(d.modals) == 0 {
		return false
	}
	n := d.modals[len(d.modals)-1]
	m, ok := d.machine(n).(*control.Dialog)
	if !ok || !m.Handles(control.Back) {
		return false
	}
	d.fire(n, m.Do(control.Back))
	d.closed(n, m)
	return true
}

// holds reports whether x is n or under it.
func holds(n, x *Node) bool {
	for ; x != nil; x = dom.ParentOf(x) {
		if x == n {
			return true
		}
	}
	return false
}

// inTopModal reports whether n is in the newest modal dialog open, which
// the page under it is inert to.
func (d *Document) inTopModal(n *Node) bool {
	return n != nil && len(d.modals) > 0 && d.scopeOf(n) == len(d.modals)
}
