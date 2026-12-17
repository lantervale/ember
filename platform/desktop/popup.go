package desktop

import (
	"bytes"
	"image/png"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// popEntry is one item of a pop-up menu as the system's glue builds it.
type popEntry struct {
	title     string
	separator bool
	// key is the key equivalent shown, "" for none, with mods (macOS's
	// mask); shortcut the same chord as a Windows menu writes it.
	key      string
	mods     uint
	shortcut string
	// icon is the item's picture as PNG, nil for none.
	icon     []byte
	disabled bool
	checked  bool
	// tag is the item's place in the chosen items, -1 for an item that
	// only opens its submenu.
	tag     int
	submenu []popEntry
}

// popEntries are the entries of items, their submenus within, and the
// items a tag stands for.
func popEntries(items []*menu.Item) ([]popEntry, []*menu.Item) {
	var tagged []*menu.Item
	entries := entriesOfPopUp(items, &tagged)

	return entries, tagged
}

func entriesOfPopUp(items []*menu.Item, tagged *[]*menu.Item) []popEntry {
	out := make([]popEntry, 0, len(items))
	for _, it := range items {
		if it.Separator() {
			out = append(out, popEntry{separator: true, tag: -1})
			continue
		}
		entry := popEntry{
			title:    it.Title(),
			disabled: it.Disabled(),
			checked:  it.Checked(),
			icon:     iconPNG(it),
			tag:      -1,
		}
		if chord, ok := it.Shortcut(); ok {
			entry.key, entry.mods = equivalentOf(chord)
			entry.shortcut = shortcutLabel(chord)
		}
		if sub := it.Submenu(); sub != nil {
			entry.submenu = entriesOfPopUp(sub.Items(), tagged)
		} else {
			entry.tag = len(*tagged)
			*tagged = append(*tagged, it)
		}
		out = append(out, entry)
	}

	return out
}

// iconPNG is the item's icon as PNG, nil for none.
func iconPNG(it *menu.Item) []byte {
	icon := it.Icon()
	if icon == nil {
		return nil
	}
	var b bytes.Buffer
	if err := png.Encode(&b, icon); err != nil {
		return nil
	}

	return b.Bytes()
}

// PopUpMenu keeps p for the loop to show between frames: the system's
// menu runs a loop of its own until it closes. A hidden run, a capture
// and a system with no menus of its own show none.
func (n *native) PopUpMenu(p *platform.PopUp) bool {
	if n.scripted || !canPopUp {
		return false
	}
	n.popUps = append(n.popUps, p)

	return true
}

// showPopUps shows the menus the windows asked to pop up, one after the
// other, and closes each with the item chosen, then lets the input see
// what the hand did while the system's menu held it.
func (d *driver) showPopUps() {
	for _, n := range d.natives {
		asked := n.popUps
		n.popUps = nil
		for _, p := range asked {
			entries, tagged := popEntries(p.Items())
			tag := n.popUp(entries, p.At())
			p.Close(chosenOf(tag, tagged))
			settleAfterPopUp(n.window.Input(), heldNow, buttonDownNow)
		}
	}
}

// chosenOf is the item of tag, nil for a menu dismissed.
func chosenOf(tag int, tagged []*menu.Item) *menu.Item {
	if tag < 0 || tag >= len(tagged) {
		return nil
	}

	return tagged[tag]
}

// popUpModifiers are the modifier keys a click into a pop-up menu may be
// held with.
//
//nolint:gochecknoglobals // lookup table
var popUpModifiers = []input.Key{
	input.KeyLeftShift,
	input.KeyRightShift,
	input.KeyLeftControl,
	input.KeyRightControl,
	input.KeyLeftAlt,
	input.KeyRightAlt,
	input.KeyLeftSuper,
	input.KeyRightSuper,
}

// popUpButtons are the mouse buttons that open a menu or choose in it.
//
//nolint:gochecknoglobals // lookup table
var popUpButtons = []input.MouseButton{
	input.MouseLeft,
	input.MouseRight,
	input.MouseMiddle,
}

// settleAfterPopUp lets go, in in, of the modifiers and buttons the hand
// let go of while the system's menu held the events: the menu took their
// release. held and down say what the system has down now. They are read
// raw, as a focused text field holding the keyboard hides keys from Down,
// not from the hand.
func settleAfterPopUp(in *input.State, held func(input.Key) bool, down func(input.MouseButton) bool) {
	feed := inputfeed.Of(in)
	for _, k := range popUpModifiers {
		if feed.RawDown(int(k)) && !held(k) {
			in.SetKey(k, false)
		}
	}
	for _, b := range popUpButtons {
		if in.Down(b) && !down(b) {
			in.SetMouseButton(b, false)
		}
	}
}

// popUpAt is at, a point in the window's points, as the system's menus
// place it.
func popUpAt(at geom.Vec2) (float64, float64) { return float64(at.X), float64(at.Y) }

// shortcutLabel is chord as a Windows menu writes it beside an item:
// Ctrl+Shift+Z.
func shortcutLabel(chord menu.Chord) string {
	var label string
	for _, m := range []struct {
		mod  menu.Mods
		name string
	}{
		{menu.Primary | menu.Control, "Ctrl+"},
		{menu.Alt, "Alt+"},
		{menu.Shift, "Shift+"},
	} {
		if chord.Mods&m.mod != 0 {
			label += m.name
		}
	}

	return label + chord.Key.String()
}
