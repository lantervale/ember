package ui

import (
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/twod"
)

// KeysFirst has OnKey hear every key pressed or repeated on the focused
// element, else the open modal dialog, else the body, before ui acts on it, as a
// page's keydown comes before the browser's own action: a focus move by
// Tab or the arrows, an activation by Enter or Space, Back by Escape.
// e.PreventDefault() keeps ui from acting on the key. Text fields always
// do so (decision 0142). Those keys emit no KeyPressed. The modifiers are
// heard as they go down too.
func KeysFirst() DocumentOption { return func(d *Document) { d.keysFirst = true } }

// heardFirst hands the keys pressed this frame to n's OnKey handlers
// before ui acts on them, when d hears keys first. Each key told is taken,
// so it goes on as no KeyPressed; it returns those a handler prevented, and the text left:
// none when the key that typed it was prevented.
func (d *Document) heardFirst(
	c *twod.Canvas,
	f inputfeed.Feed,
	in *input.State,
	n *Node,
	taken *keySet,
) (keySet, []rune) {
	var prevented keySet
	typed := in.Text()
	if !d.keysFirst || c == nil || c.World() == nil {
		return prevented, typed
	}
	n = d.keysGoTo(n)
	if n == nil || !d.heardKeys(n, EventKey) {
		return prevented, typed
	}
	w := c.World()
	text := string(typed)
	for k := input.Key(0); k <= input.KeyMenu; k++ {
		if !f.RawPressed(int(k)) && !f.RawRepeated(int(k)) {
			continue
		}
		if modifier(k) {
			d.dispatch(w, d.keyPressed(f, n, k, ""))
			continue
		}
		e := d.keyPressed(f, n, k, text)
		taken.add(k)
		if d.dispatch(w, e) {
			prevented.add(k)
			if text != "" {
				typed = nil
			}
		}
		text = ""
	}
	return prevented, typed
}

// keysGoTo is where a key goes with n focused, nil for nothing: n, else the open modal dialog,
// else the body.
func (d *Document) keysGoTo(n *Node) *Node {
	switch {
	case n != nil:
		return n
	case len(d.modals) > 0:
		return d.modals[len(d.modals)-1]
	default:
		return d.unfocused()
	}
}

// keyReleased is a key let go of with Node focused, as KeyPressed is one pressed: the callbacks
// alone are told, and no World event.
type keyReleased struct {
	Node    *Node
	Key     input.Key
	Command bool
	Shift   bool
	Alt     bool
	Control bool
	Super   bool
}

// keysUp tells the OnKeyUp callbacks of the keys let go of this frame, n focused.
func (d *Document) keysUp(c *twod.Canvas, f inputfeed.Feed, n *Node) {
	if c == nil || c.World() == nil || !f.Changed() {
		return
	}
	n = d.keysGoTo(n)
	if n == nil || !d.heardKeys(n, EventKeyUp) {
		return
	}

	for k := input.Key(0); k <= input.KeyMenu; k++ {
		if !f.RawReleased(int(k)) {
			continue
		}
		held := d.keyPressed(f, n, k, "")
		d.dispatch(c.World(), keyReleased{
			Node:    held.Node,
			Key:     k,
			Command: held.Command,
			Shift:   held.Shift,
			Alt:     held.Alt,
			Control: held.Control,
			Super:   held.Super,
		})
	}
}
