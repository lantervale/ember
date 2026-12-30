package ui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

// popoverKind is what an element's popover attribute makes it.
type popoverKind uint8

const (
	notPopover popoverKind = iota
	autoPopover
	hintPopover
	manualPopover
)

func popoverOf(n *Node) popoverKind {
	if n == nil || n.IsText() {
		return notPopover
	}
	v, ok := n.Attr("popover")
	switch {
	case !ok:
		return notPopover
	case v == "" || strings.EqualFold(v, "auto"):
		return autoPopover
	case strings.EqualFold(v, "hint"):
		return hintPopover
	}
	return manualPopover
}

// popover is an open popover: the element that showed it, its implicit
// anchor, if any.
type popover struct {
	kind   popoverKind
	source *Node
}

// ShowPopover shows the popover n in the top layer, as HTML's
// showPopover({source}), emitting Toggled: source, if any, is its implicit anchor, which
// position-anchor's normal and auto name. Showing an auto popover hides
// the auto and hint popovers open that are none of its ancestors, a hint
// popover the other hints.
func (d *Document) ShowPopover(n, source *Node) {
	kind := popoverOf(n)
	if kind == notPopover || d.PopoverOpen(n) {
		return
	}
	if kind != manualPopover {
		keep := d.popoverAncestor(n, source)
		for i := len(d.popovers) - 1; i >= 0; i-- {
			p := d.popovers[i]
			if p == keep || kind == hintPopover && d.openPopovers[p].kind == autoPopover {
				break
			}
			d.HidePopover(p)
		}
		d.popovers = append(d.popovers, n)
	}
	if d.openPopovers == nil {
		d.openPopovers = map[*Node]*popover{}
	}
	d.openPopovers[n] = &popover{kind: kind, source: source}
	dom.Data(n).SetTopLayer(control.NextLayer())
	dom.SetState(n, dom.PopoverOpen, true)
	d.events = append(d.events, Toggled{n})
}

// HidePopover hides the popover n, and the auto and hint popovers shown
// after it.
func (d *Document) HidePopover(n *Node) {
	if !d.PopoverOpen(n) {
		return
	}
	if i := slices.Index(d.popovers, n); i >= 0 {
		for len(d.popovers) > i+1 {
			d.HidePopover(d.popovers[len(d.popovers)-1])
		}
		d.popovers = d.popovers[:i]
	}
	delete(d.openPopovers, n)
	if d.leavingTop == nil {
		d.leavingTop = map[*Node]bool{}
	}
	d.leavingTop[n] = true
	dom.SetState(n, dom.PopoverOpen, false)
	d.events = append(d.events, Toggled{n})
}

// TogglePopover shows the popover n when it is hidden, else hides it.
func (d *Document) TogglePopover(n, source *Node) {
	if d.PopoverOpen(n) {
		d.HidePopover(n)
		return
	}
	d.ShowPopover(n, source)
}

// PopoverOpen reports whether the popover n is shown.
func (d *Document) PopoverOpen(n *Node) bool {
	_, ok := d.openPopovers[n]
	return ok
}

// popoverAncestor is the newest open auto or hint popover n, shown by
// source, belongs to: one holding n or source, or one source belongs to.
func (d *Document) popoverAncestor(n, source *Node) *Node {
	for i := len(d.popovers) - 1; i >= 0; i-- {
		p := d.popovers[i]
		if p == n {
			continue
		}
		if holds(p, n) || source != nil && holds(p, source) {
			return p
		}
	}
	return nil
}

// implicitAnchor is the element that showed the open popover n.
func (d *Document) implicitAnchor(n *Node) *Node {
	if p := d.openPopovers[n]; p != nil {
		return p.source
	}
	return nil
}

// popoverClick is a click on n: a button with popovertarget shows, hides
// or toggles, as its popovertargetaction says, the popover of that id,
// itself its implicit anchor. One that sends its form only does that.
func (d *Document) popoverClick(n *Node) {
	id, ok := n.Attr("popovertarget")
	if !ok || disabledField(n) || sendsForm(n) {
		return
	}
	target := d.ByID(id)
	if popoverOf(target) == notPopover {
		return
	}
	action, _ := n.Attr("popovertargetaction")
	switch strings.ToLower(action) {
	case "show":
		d.ShowPopover(target, n)
	case "hide":
		d.HidePopover(target)
	default:
		d.TogglePopover(target, n)
	}
}

// lightDismiss hides, on a press at hovered (the element pressed and those
// above it), the auto and hint popovers it is outside of: those after
// the newest one holding it or shown by it.
func (d *Document) lightDismiss(hovered []*Node) {
	if len(d.popovers) == 0 {
		return
	}
	var at *Node
	if len(hovered) > 0 {
		at = hovered[0]
	}
	keep := -1
	for i, p := range d.popovers {
		if at != nil && (holds(p, at) || d.openPopovers[p].source != nil && holds(d.openPopovers[p].source, at)) {
			keep = i
		}
	}
	for len(d.popovers) > keep+1 {
		d.HidePopover(d.popovers[keep+1])
	}
}

// popoverPressedAt is the newest auto or hint popover open that a press at hovered in a page for
// browsers belongs to: one that it is in, or that a button there names. It is nil for none.
func (d *Document) popoverPressedAt(hovered []*Node) *Node {
	for _, p := range slices.Backward(d.popovers) {
		belongs := func(n *Node) bool { return n == p || d.popoverNamedBy(n) == p }
		if slices.ContainsFunc(hovered, belongs) {
			return p
		}
	}

	return nil
}

// popoverNamedBy is the element that the button n names by its commandfor, whatever its command, or
// else by its popovertarget, nil for none. A button that sends a form names none, as in Chrome.
func (d *Document) popoverNamedBy(n *Node) *Node {
	target, targets := n.Attr("popovertarget")
	command, commands := n.Attr("commandfor")
	commands = commands && dom.TagOf(n) == dom.Button
	if !targets && !commands || !isButton(n) || disabledField(n) {
		return nil
	}

	kind, _ := n.Attr("type")
	saysSubmit := strings.EqualFold(kind, typeSubmit)
	if sendsForm(n) && (saysSubmit || !commands) {
		return nil
	}

	if commands {
		if commanded := d.ByID(command); commanded != nil {
			return commanded
		}
	}
	if !targets {
		return nil
	}

	return d.ByID(target)
}

// isButton reports whether n is one of HTML's buttons, whatever else may be pressed.
func isButton(n *Node) bool {
	if dom.TagOf(n) != dom.Input {
		return dom.TagOf(n) == dom.Button
	}

	switch inputType(n) {
	case typeButton, typeSubmit, typeReset, typeImage:
		return true
	}

	return false
}

// popoverPress is a press in a page for browsers, which dismisses as it comes up: its scripts hear
// of the pointer first. in is the popover it went down in, nil for none, and outside are those open
// then that it was outside of.
type popoverPress struct {
	in      *Node
	outside map[*Node]*popover
}

func (d *Document) popoverPressAt(hovered []*Node) popoverPress {
	if d.inFrame(hovered) {
		return popoverPress{}
	}

	in := d.popoverPressedAt(hovered)
	outside := map[*Node]*popover{}
	for _, p := range d.popovers[slices.Index(d.popovers, in)+1:] {
		outside[p] = d.openPopovers[p]
	}

	return popoverPress{in: in, outside: outside}
}

// dismissOnRelease hides what the press was outside of where it comes up in the popover it went
// down in, or outside of all as it was. One that the page showed since, or showed again, stays, and so
// do all where the program prevented the click: it heard of the release first, and answers for it.
// What holds the pointer has the release wherever it comes up.
func (d *Document) dismissOnRelease(hovered []*Node) {
	press := d.popoverPress
	d.popoverPress = popoverPress{}
	if d.capture != nil {
		hovered = chain(d.capture)
	}
	if d.clickPrevented || d.inFrame(hovered) || d.popoverPressedAt(hovered) != press.in {
		return
	}

	for _, n := range slices.Clone(d.popovers) {
		shown, was := press.outside[n]
		if was && d.openPopovers[n] == shown {
			d.HidePopover(n)
		}
	}
}

// backFromPopover hides the newest auto or hint popover on Escape,
// reporting whether there was one.
func (d *Document) backFromPopover() bool {
	if len(d.popovers) == 0 {
		return false
	}
	d.HidePopover(d.popovers[len(d.popovers)-1])
	return true
}

// OpenPopovers are the popovers shown, in the order they joined the top
// layer, the highest last.
func (d *Document) OpenPopovers() []*Node {
	out := make([]*Node, 0, len(d.openPopovers))
	for n := range d.openPopovers {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b *Node) int {
		return cmp.Compare(dom.Data(a).TopLayer(), dom.Data(b).TopLayer())
	})
	return out
}

// PopoverSource is the element that showed the popover n, its implicit
// anchor, nil for none or when n is not shown.
func (d *Document) PopoverSource(n *Node) *Node { return d.implicitAnchor(n) }

// backFromTop hides the newest popover, else closes the newest modal
// dialog, on Escape, reporting whether one took it.
func (d *Document) backFromTop() bool { return d.backFromPopover() || d.backFromModal() }

// inFrame reports whether hovered is in a Document that an iframe shows, whose presses are its own.
func (d *Document) inFrame(hovered []*Node) bool {
	return len(hovered) > 0 && d.Frame(hovered[0]) != nil
}
