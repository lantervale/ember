package desktop

import (
	"unicode"

	"github.com/go-gl/glfw/v3.3/glfw"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform/menu"
)

// initGLFW starts GLFW, ember building the macOS menu bar itself.
func initGLFW() error {
	menusBeforeInit()
	if err := glfw.Init(); err != nil {
		return err
	}
	menusAfterInit()

	return nil
}

// The modifier masks of a macOS key equivalent, NSEventModifierFlags'.
const (
	shiftMask   uint = 1 << 17
	controlMask uint = 1 << 18
	optionMask  uint = 1 << 19
	commandMask uint = 1 << 20
)

// barEntry is one item of the macOS menu bar as built: what the darwin
// glue turns into an NSMenuItem.
type barEntry struct {
	title     string
	separator bool
	// key is the key equivalent, "" for none, pressed with mods.
	key  string
	mods uint
	// selector is a standard AppKit action, sent up its responder chain
	// (Hide, Quit…); chosen what ember does when there is none.
	selector string
	chosen   chosen
	disabled bool
	checked  bool
	submenu  []barEntry
	// windows marks the Window menu, where AppKit lists the windows.
	windows bool
}

// chosen is what choosing an entry does: run a model item, or, for an
// item with a role and no action of its own, press its chord into the
// window in front.
type chosen struct {
	item  *menu.Item
	chord menu.Chord
	press bool
}

// macBar is the macOS menu bar of a program named app showing program, its
// menus or nil: the program's menu, the menus of menu.Bar, the standard
// Edit menu among them, and the Window menu. The program's About is in the
// program's menu alone.
func macBar(app string, program *menu.Menu) []barEntry {
	var menus []barEntry
	for _, it := range menu.Bar(program) {
		entry := barEntry{
			title:   it.Title(),
			submenu: entriesOf(it.Submenu().Items()),
		}
		menus = append(menus, entry)
	}
	menus, about := takeAbout(menus)
	if about == nil {
		own := standard("About "+app, aboutPanel, "", 0)
		about = &own
	}

	bar := []barEntry{appMenu(app, *about)}
	bar = append(bar, menus...)
	window := barEntry{
		title:   "Window",
		windows: true,
		submenu: []barEntry{
			standard("Minimize", "performMiniaturize:", "m", commandMask),
			standard("Zoom", "performZoom:", "", 0),
		},
	}

	return append(bar, window)
}

// takeAbout is entries without the items of the role menu.About, and the first of them, nil for none. A menu it
// leaves empty goes too, and so does a line left at an end or beside another.
func takeAbout(entries []barEntry) ([]barEntry, *barEntry) {
	var about *barEntry
	kept := make([]barEntry, 0, len(entries))
	for _, e := range entries {
		if e.isAbout() {
			if about == nil {
				about = &e
			}
			continue
		}

		rest, within := takeAbout(e.submenu)
		if within != nil {
			if about == nil {
				about = within
			}
			if len(rest) == 0 {
				continue
			}
			e.submenu = rest
		}
		kept = append(kept, e)
	}
	if about == nil {
		return entries, nil
	}

	return betweenLines(kept), about
}

// isAbout reports an item of the role menu.About.
func (e barEntry) isAbout() bool {
	return e.submenu == nil && e.chosen.item != nil && e.chosen.item.Role() == menu.About
}

// betweenLines are entries with no separator at either end, nor two in a row.
func betweenLines(entries []barEntry) []barEntry {
	out := make([]barEntry, 0, len(entries))
	for _, e := range entries {
		doubled := len(out) == 0 || out[len(out)-1].separator
		if e.separator && doubled {
			continue
		}
		out = append(out, e)
	}
	if n := len(out); n > 0 && out[n-1].separator {
		out = out[:n-1]
	}

	return out
}

// aboutPanel is AppKit's action that opens its standard About panel.
const aboutPanel = "orderFrontStandardAboutPanel:"

// appMenu is the program's own menu, under its name: about, Hide and Quit.
func appMenu(app string, about barEntry) barEntry {
	separator := barEntry{separator: true}
	items := []barEntry{
		about,
		separator,
		standard("Hide "+app, "hide:", "h", commandMask),
		standard("Hide Others", "hideOtherApplications:", "h", commandMask|optionMask),
		standard("Show All", "unhideAllApplications:", "", 0),
		separator,
		standard("Quit "+app, "terminate:", "q", commandMask),
	}

	return barEntry{title: app, submenu: items}
}

// standard is an entry sending selector, AppKit's own action.
func standard(title, selector, key string, mods uint) barEntry {
	return barEntry{title: title, selector: selector, key: key, mods: mods}
}

// entriesOf are the entries of a menu's items, its submenus within.
func entriesOf(items []*menu.Item) []barEntry {
	out := make([]barEntry, 0, len(items))
	for _, it := range items {
		if it.Separator() {
			out = append(out, barEntry{separator: true})
			continue
		}
		entry := barEntry{
			title:    it.Title(),
			chosen:   chosen{item: it},
			disabled: it.Disabled(),
			checked:  it.Checked(),
		}
		if it.Role() == menu.About && !it.HasAction() {
			entry.selector = aboutPanel
		}
		if chord, ok := it.Shortcut(); ok {
			entry.key, entry.mods = equivalentOf(chord)
			entry.chosen.chord = chord
			entry.chosen.press = it.Role() != menu.NoRole
		}
		if sub := it.Submenu(); sub != nil {
			entry.submenu = entriesOf(sub.Items())
		}
		out = append(out, entry)
	}
	return out
}

// equivalentOf is chord as a macOS key equivalent and its modifier mask;
// "" for a key AppKit can't match, which the item then shows without.
func equivalentOf(chord menu.Chord) (string, uint) {
	key, ok := keyEquivalent(chord.Key)
	if !ok {
		return "", 0
	}
	var mask uint
	for _, m := range []struct {
		mod  menu.Mods
		mask uint
	}{
		{menu.Primary, commandMask},
		{menu.Shift, shiftMask},
		{menu.Alt, optionMask},
		{menu.Control, controlMask},
	} {
		if chord.Mods&m.mod != 0 {
			mask |= m.mask
		}
	}
	return key, mask
}

// functionKeys are the keys AppKit matches by its function-key characters,
// and the editing keys by their control characters.
//
//nolint:gochecknoglobals,exhaustive // lookup table of the keys AppKit matches by a character of their own
var functionKeys = map[input.Key]rune{
	input.KeyEnter:     '\r',
	input.KeyTab:       '\t',
	input.KeyEscape:    0x1b,
	input.KeyBackspace: '\b',
	input.KeyUp:        0xf700,
	input.KeyDown:      0xf701,
	input.KeyLeft:      0xf702,
	input.KeyRight:     0xf703,
	input.KeyDelete:    0xf728,
	input.KeyHome:      0xf729,
	input.KeyEnd:       0xf72b,
	input.KeyPageUp:    0xf72c,
	input.KeyPageDown:  0xf72d,
}

// keyEquivalent is the character AppKit matches for k: a printable key's
// own, a letter in lower case (its modifiers apart), a function key's
// NSFunctionKey character; false for a key it can't match.
func keyEquivalent(k input.Key) (string, bool) {
	if r, ok := functionKeys[k]; ok {
		return string(r), true
	}
	if k >= input.KeyF1 && k <= input.KeyF12 {
		f1 := rune(0xf704)
		return string(f1 + rune(k-input.KeyF1)), true
	}
	if k >= input.KeySpace && k <= input.KeyGraveAccent {
		r := unicode.ToLower(rune(k))
		return string(r), true
	}
	return "", false
}
