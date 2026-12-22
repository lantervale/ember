package platform

import (
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform/menu"
)

// PopUp is a menu of the system's own a window pops up where the program
// asked, until the user chooses an item or dismisses it (decision 0292).
type PopUp struct {
	window *Window
	items  []*menu.Item
	at     geom.Vec2
	text   string
	closed bool
	chosen *menu.Item
}

// Window is the window the menu pops up over.
func (p *PopUp) Window() *Window { return p.window }

// Items are the menu's items.
func (p *PopUp) Items() []*menu.Item { return p.items }

// At is where the menu's top-left corner shows, in the window's points.
func (p *PopUp) At() geom.Vec2 { return p.at }

// SelectedText is the text the menu opens over, "" for none.
func (p *PopUp) SelectedText() string { return p.text }

// PopUpOption sets how a menu pops up.
type PopUpOption func(*PopUp)

// SelectedText says the menu opens over text the user selected, and has
// the system add its own items on it: on macOS Look Up and Translate
// before the program's items, Share and the user's Services after. The
// system carries them out: one chosen closes the menu with no item of the
// program's. Look Up and Translate read the first 50,000 characters of a
// longer text, Share and Services have it all. Elsewhere, and over spaces
// alone, it adds nothing.
func SelectedText(text string) PopUpOption {
	return func(p *PopUp) { p.text = text }
}

// Close closes the menu with chosen, nil when the user dismissed it: the
// backend does, or a test in the user's place. Only the first close
// counts.
func (p *PopUp) Close(chosen *menu.Item) {
	if p.closed {
		return
	}
	p.closed = true
	p.chosen = chosen
}

// Closed reports whether the menu was closed.
func (p *PopUp) Closed() bool { return p.closed }

// Chosen is the item the user chose, nil while open or when dismissed.
func (p *PopUp) Chosen() *menu.Item { return p.chosen }

// MenuPopper is a backend that pops up the system's own menus.
type MenuPopper interface {
	// PopUpMenu shows p between frames, as the system's menus hold the
	// loop while they show, and closes it once the user has; false when
	// the backend cannot show one now.
	PopUpMenu(p *PopUp) bool
}

// PopUpMenuClosed is emitted, as a frame begins, for a menu popped up over
// Window that closed since the last frame: Item is the one chosen, whose
// action has run, nil when the user dismissed the menu or chose one of the
// system's own items (SelectedText).
type PopUpMenuClosed struct {
	Window *Window
	Item   *menu.Item
}

// PopUpMenu pops up a menu of the system's own holding items, its
// top-left corner at at in the window's points: a context menu. It
// reports whether it does: on macOS and Windows it shows between this
// frame and the next, and a PopUpMenuClosed says how it closed; on Linux,
// the web, in a hidden run, a capture or a test it is false, and the
// program draws its own.
func (w *Window) PopUpMenu(items []*menu.Item, at geom.Vec2, opts ...PopUpOption) bool {
	if w.backend == nil {
		return false
	}
	popper, ok := w.backend.(MenuPopper)
	if !ok {
		return false
	}
	p := &PopUp{
		window: w,
		items:  items,
		at:     at,
	}
	for _, o := range opts {
		o(p)
	}
	if !popper.PopUpMenu(p) {
		return false
	}
	w.popUps = append(w.popUps, p)
	w.RequestFrame()

	return true
}

// TakeClosedPopUps returns and forgets the menus popped up over the window
// that have closed, in the order they were asked. Called by the World's
// windows.
func (w *Window) TakeClosedPopUps() []*PopUp {
	var closed []*PopUp
	for _, p := range w.popUps {
		if p.closed {
			closed = append(closed, p)
		}
	}
	w.popUps = slices.DeleteFunc(w.popUps, (*PopUp).Closed)

	return closed
}
