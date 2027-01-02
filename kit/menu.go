package kit

import (
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// Menu is a box of class "kit-menu" and role menu holding
// MenuItems, SubMenus and Separators. ui gives it WAI-ARIA's menu
// behaviour: it opens from its MenuBarItem, SubMenu or MenuButton (or by
// its open attribute), the arrows, Home, End and typing move in it,
// Escape closes it, and choosing an item emits ui.Clicked for it and
// closes the menus. A menu holding a CheckMenuItem or RadioMenuItem lines
// its other items' text up with theirs, past the check.
func Menu(items ...*ui.Node) *ui.Node { return newMenu(menuStyle, items) }

// newMenu is a menu of the whole style look.
func newMenu(look *style.Style, items []*ui.Node) *ui.Node {
	menu := newBox(
		ui.Class("kit-menu"),
		ui.BaseStyle(look),
		ui.Attr("role", "menu"),
	)
	menu.Append(items...)
	if slices.ContainsFunc(items, hasCheck) {
		menu.SetAttr(withChecks, "")
	}

	return menu
}

// hasCheck reports a CheckMenuItem or a RadioMenuItem.
func hasCheck(item *ui.Node) bool {
	role, _ := item.Attr("role")

	return role == "menuitemcheckbox" || role == "menuitemradio"
}

// MenuItem is a box of class "kit-menu-item" and role
// menuitem showing text, and a Shortcut if given;
// ui.Attr("aria-disabled", "true") greys it out and skips it.
func MenuItem(text string, args ...ui.Arg) *ui.Node {
	item := newMenuItem(
		menuItemStyle,
		"menuitem",
		text,
		newMenuLabel(text),
	)
	for _, arg := range args {
		arg.Apply(item)
	}

	return item
}

// newMenuItem is an item of a menu, of the whole style look, playing role and named text.
func newMenuItem(look *style.Style, role, text string, args ...ui.Arg) *ui.Node {
	item := newBox(
		ui.Class("kit-menu-item"),
		ui.BaseStyle(look),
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
		ui.BaseStyle(menuLabelStyle),
		ui.Text(text),
	)
}

func newMenuCheck(tick string) *ui.Node {
	return newText(
		ui.Class("kit-menu-check"),
		ui.BaseStyle(menuCheckStyle),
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
		checkItemStyle,
		role,
		text,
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
	shownShortcut(s).Apply(n)
}

// shownShortcut is a shortcut the item shows and is not chosen by: the window hears its key.
type shownShortcut string

func (s shownShortcut) Apply(n *ui.Node) {
	label := string(s)
	if runtime.GOOS != "darwin" {
		label = strings.ReplaceAll(label, "Cmd", "Ctrl")
	}
	shown := newText(
		ui.Class("kit-shortcut"),
		ui.BaseStyle(menuAsideStyle),
		ui.Text(label),
	)
	n.Append(shown)
}

// SubMenu is a menu item opening a menu of items beside it, an arrow at
// its right.
func SubMenu(text string, items ...*ui.Node) *ui.Node {
	arrow := newText(
		ui.Class("kit-submenu-arrow"),
		ui.BaseStyle(menuAsideStyle),
		ui.Text("▸"),
	)

	return newMenuItem(
		menuItemStyle,
		"menuitem",
		text,
		ui.Class("kit-submenu"),
		ui.Attr("aria-haspopup", "menu"),
		newMenuLabel(text),
		arrow,
		newMenu(subMenuStyle, items),
	)
}

// MenuBar is a box of class "kit-menu-bar" and role
// menubar holding MenuBarItems, one Tab stop, the arrows moving along it
// and between its open menus, a hovered item switching the open one.
func MenuBar(items ...*ui.Node) *ui.Node {
	bar := newBox(
		ui.Class("kit-menu-bar"),
		ui.BaseStyle(menuBarStyle),
		ui.Attr("role", "menubar"),
	)
	bar.Append(items...)

	return bar
}

// MenuBarItem is a menu bar's title, such as File, opening menu under it.
func MenuBarItem(title string, menu *ui.Node) *ui.Node {
	return newText(
		ui.Class("kit-menu-bar-item"),
		ui.BaseStyle(menuBarItemStyle),
		ui.Attr("role", "menuitem"),
		ui.Attr("aria-haspopup", "menu"),
		ui.Text(title),
		menu,
	)
}

// MenuButton is a kit Button opening menu under it, as a pop-up menu.
func MenuButton(text string, menu *ui.Node, args ...ui.Arg) *ui.Node {
	return Button(text, append([]ui.Arg{ui.Class("kit-menu-button"), ui.Attr("aria-haspopup", "menu"), menu}, args...)...)
}
