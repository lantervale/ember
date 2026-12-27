package kit

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui"
)

// Menu is a box of class "kit-menu" and role menu holding
// MenuItems, SubMenus and Separators. ui gives it WAI-ARIA's menu
// behaviour: it opens from its MenuBarItem, SubMenu or MenuButton (or by
// its open attribute), the arrows, Home, End and typing move in it,
// Escape closes it, and choosing an item emits ui.Clicked for it and
// closes the menus. A menu holding a CheckMenuItem or RadioMenuItem lines
// its other items' text up with theirs, past the check.
func Menu(items ...*ui.Node) *ui.Node {
	m := newBox(
		ui.Class("kit-menu"),
		ui.DefaultStyle(menuStyle),
		ui.Attr("role", "menu"),
	)
	m.Append(items...)
	for _, it := range items {
		if r, _ := it.Attr("role"); r == "menuitemcheckbox" || r == "menuitemradio" {
			m.AddClass("kit-checks")
			ui.DefaultStyle(menuOfChecksStyle).Apply(m)
			break
		}
	}
	return m
}

// MenuItem is a box of class "kit-menu-item" and role
// menuitem showing text, and a Shortcut if given;
// ui.Attr("aria-disabled", "true") greys it out and skips it.
func MenuItem(text string, args ...ui.Arg) *ui.Node {
	item := newMenuItem(
		"menuitem",
		text,
		newMenuLabel(text),
	)
	for _, arg := range args {
		arg.Apply(item)
	}

	return item
}

// newMenuItem is an item of a menu playing role, named text.
func newMenuItem(role, text string, args ...ui.Arg) *ui.Node {
	item := newBox(
		ui.Class("kit-menu-item"),
		ui.DefaultStyle(menuItemStyle),
		ui.Attr("role", role),
		ui.Attr("aria-label", text),
	)
	for _, arg := range args {
		arg.Apply(item)
	}

	return item
}

func newMenuLabel(text string) *ui.Node {
	return newText(
		ui.Class("kit-menu-label"),
		ui.DefaultStyle(menuLabelStyle),
		ui.Text(text),
	)
}

func newMenuCheck(tick string) *ui.Node {
	return newText(
		ui.Class("kit-menu-check"),
		ui.DefaultStyle(menuCheckStyle),
		ui.Text(tick),
	)
}

// CheckMenuItem is a MenuItem of role menuitemcheckbox, a check before its text while on:
// choosing it turns it, then emits ui.Clicked; Document.Checked reads it.
func CheckMenuItem(text string, on bool, args ...ui.Arg) *ui.Node {
	return checkable("menuitemcheckbox", text, on, args)
}

// RadioMenuItem is a MenuItem of role menuitemradio: choosing it checks it and unchecks the
// other radio items of its menu, or of its ui.Attr("role", "group") inside the menu.
func RadioMenuItem(text string, on bool, args ...ui.Arg) *ui.Node {
	return checkable("menuitemradio", text, on, args)
}

func checkable(role, text string, on bool, args []ui.Arg) *ui.Node {
	item := newMenuItem(
		role,
		text,
		ui.DefaultStyle(checkItemStyle),
		ui.Attr("aria-checked", strconv.FormatBool(on)),
		newMenuCheck("✓"),
		newMenuLabel(text),
	)
	for _, arg := range args {
		arg.Apply(item)
	}

	return item
}

// Shortcut is a menu item's shortcut, such as "Cmd+S" or "Cmd+Shift+Z" or "Backspace", Cmd
// being Command on macOS and Control elsewhere: shown at its right in the muted colour (Cmd
// reading Ctrl off macOS) and set as its aria-keyshortcuts, which chooses the item when
// pressed while its Document is drawn and not under another's modal (see ui's menus).
func Shortcut(keys string) ui.Arg { return shortcut(keys) }

type shortcut string

func (s shortcut) Apply(n *ui.Node) {
	n.SetAttr("aria-keyshortcuts", string(s))
	label := string(s)
	if runtime.GOOS != "darwin" {
		label = strings.ReplaceAll(label, "Cmd", "Ctrl")
	}
	shown := newText(
		ui.Class("kit-shortcut"),
		ui.DefaultStyle(menuAsideStyle),
		ui.Text(label),
	)
	n.Append(shown)
}

// SubMenu is a menu item opening a menu of items beside it, an arrow at
// its right.
func SubMenu(text string, items ...*ui.Node) *ui.Node {
	arrow := newText(
		ui.Class("kit-submenu-arrow"),
		ui.DefaultStyle(menuAsideStyle),
		ui.Text("▸"),
	)

	return newMenuItem(
		"menuitem",
		text,
		ui.Class("kit-submenu"),
		ui.Attr("aria-haspopup", "menu"),
		newMenuLabel(text),
		arrow,
		Menu(items...),
	)
}

// MenuBar is a box of class "kit-menu-bar" and role
// menubar holding MenuBarItems, one Tab stop, the arrows moving along it
// and between its open menus, a hovered item switching the open one.
func MenuBar(items ...*ui.Node) *ui.Node {
	b := newBox(ui.Class("kit-menu-bar"), ui.Attr("role", "menubar"))
	b.Append(items...)
	return b
}

// MenuBarItem is a menu bar's title, such as File, opening menu under it.
func MenuBarItem(title string, menu *ui.Node) *ui.Node {
	return newText(ui.Class("kit-menu-bar-item"), ui.Attr("role", "menuitem"), ui.Attr("aria-haspopup", "menu"),
		ui.Text(title), menu)
}

// MenuButton is a kit Button opening menu under it, as a pop-up menu.
func MenuButton(text string, menu *ui.Node, args ...ui.Arg) *ui.Node {
	button := Button(
		text,
		ui.Class("kit-menu-button"),
		ui.DefaultStyle(menuButtonStyle),
		ui.Attr("aria-haspopup", "menu"),
		menu,
	)
	for _, arg := range args {
		arg.Apply(button)
	}

	return button
}
