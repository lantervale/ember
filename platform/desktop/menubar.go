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

// chosen is what choosing an entry does: run a model item, or press a
// chord into the window in front.
type chosen struct {
	item  *menu.Item
	chord menu.Chord
	press bool
}

// editTitle is the title of a program's Edit menu.
const editTitle = "Edit"

// macBar is the macOS menu bar of a program named app showing program, its
// menus or nil: the program's menu, the program's menus, a standard Edit
// menu when it has none of its own, and the Window menu.
func macBar(app string, program *menu.Menu) []barEntry {
	bar := []barEntry{appMenu(app)}
	hasEdit := false
	if program != nil {
		for _, it := range program.Items() {
			if it.Submenu() == nil {
				continue
			}
			hasEdit = hasEdit || it.Title() == editTitle
			bar = append(bar, barEntry{title: it.Title(), submenu: entriesOf(it.Submenu().Items())})
		}
	}
	if !hasEdit {
		bar = append(bar, editMenu())
	}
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

// appMenu is the program's own menu, under its name: About, Hide and Quit.
func appMenu(app string) barEntry {
	separator := barEntry{separator: true}
	items := []barEntry{
		standard("About "+app, "orderFrontStandardAboutPanel:", "", 0),
		separator,
		standard("Hide "+app, "hide:", "h", commandMask),
		standard("Hide Others", "hideOtherApplications:", "h", commandMask|optionMask),
		standard("Show All", "unhideAllApplications:", "", 0),
		separator,
		standard("Quit "+app, "terminate:", "q", commandMask),
	}

	return barEntry{title: app, submenu: items}
}

// editMenu is the standard Edit menu, its items pressing their chords into
// the window in front, so ember's text fields do what they do for the keys.
func editMenu() barEntry {
	items := []barEntry{
		pressing("Undo", input.KeyZ, menu.Primary),
		pressing("Redo", input.KeyZ, menu.Primary|menu.Shift),
		{separator: true},
		pressing("Cut", input.KeyX, menu.Primary),
		pressing("Copy", input.KeyC, menu.Primary),
		pressing("Paste", input.KeyV, menu.Primary),
		pressing("Select All", input.KeyA, menu.Primary),
	}

	return barEntry{title: editTitle, submenu: items}
}

// standard is an entry sending selector, AppKit's own action.
func standard(title, selector, key string, mods uint) barEntry {
	return barEntry{title: title, selector: selector, key: key, mods: mods}
}

// pressing is an entry pressing key with mods into the window in front.
func pressing(title string, key input.Key, mods menu.Mods) barEntry {
	chord := menu.Chord{Key: key, Mods: mods}
	entry := barEntry{title: title, chosen: chosen{chord: chord, press: true}}
	entry.key, entry.mods = equivalentOf(chord)

	return entry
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
		if chord, ok := it.Shortcut(); ok {
			entry.key, entry.mods = equivalentOf(chord)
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
