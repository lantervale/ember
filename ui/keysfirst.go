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
// do so (decision 0142). Those keys emit no KeyPressed.
func KeysFirst() DocumentOption { return func(d *Document) { d.keysFirst = true } }

// heardFirst hands the keys pressed this frame to n's OnKey handlers
// before ui acts on them, when d hears keys first. Each key told is taken,
// so it goes on as no KeyPressed; it returns those a handler prevented.
func (d *Document) heardFirst(c *twod.Canvas, f inputfeed.Feed, in *input.State, n *Node, taken *keySet) keySet {
	var prevented keySet
	if !d.keysFirst || c == nil || c.World() == nil {
		return prevented
	}
	if n == nil && len(d.modals) > 0 {
		n = d.modals[len(d.modals)-1]
	}
	if n == nil {
		n = d.unfocused()
	}
	if n == nil || !d.heardKeys(n) {
		return prevented
	}
	w := c.World()
	text := string(in.Text())
	for k := input.Key(0); k <= input.KeyMenu; k++ {
		if modifier(k) || !f.RawPressed(int(k)) && !f.RawRepeated(int(k)) {
			continue
		}
		e := d.keyPressed(f, n, k, text)
		text = ""
		taken.add(k)
		if d.dispatch(w, e) {
			prevented.add(k)
		}
	}
	return prevented
}
