# Menus

A notes window with its own menus: File, Edit and View. On macOS they show in the top bar, after the program's own menu; on Windows and Linux the same menus are a bar at the top of the window. File's New empties the note, and Save stays greyed out until the note changes. Edit holds Undo, Cut, Copy, Paste and the rest, plus the program's own Find. View's Wrap checks and unchecks itself.

## One description of the menus

The menus are described once, with `platform/menu`. That is plain Go: it draws nothing, and each platform shows it its own way.

- `menu.New` holds the bar's menus; `menu.Submenu("File", items…)` is one menu.
- `menu.NewItem(title, options…)` is an item. Its options are `menu.Shortcut(key, menu.Primary)`, `menu.Action(fn)`, `menu.Disabled()` and `menu.Checked()`.
- `menu.Separator()` draws a line between items.
- `menu.Primary` is Command on macOS and Control elsewhere.

The program changes an item while it runs with `SetDisabled`, `SetChecked` and `SetTitle`. The menus show the change on the next frame, wherever they are drawn.

[notes.go](../../examples/12-menus/notes.go)

## The Edit menu

Every program gets the standard Edit menu: Undo, Redo, Cut, Copy, Paste and Select All, which edit the focused text field. Chosen in the window's bar, they edit the field the menu took the focus from, and give it the focus back.

- Without an Edit menu of its own, the program gets it right after File, as on a Mac.
- With one, the program's items come after the standard ones, past a line. Here that is Find.
- An item of the program's titled like a standard one, such as Undo, takes that one's place.

On a Mac the shortcuts are the Edit menu's: Command-Z, Command-Shift-Z, Command-X, Command-C, Command-V and Command-A. macOS hands them to the menu before the window sees them, and the item presses its keys into the focused text field, with the Command the hand already holds. The field acts at the first press, in a window drawing on demand too.

## Where it works

The window gets its menus with `platform.Menus(m)`. `win.SetMenus` changes them while it runs.

| System | Where |
|---|---|
| macOS | the top bar, between the program's own menu (About, Hide, Quit) and Window, which lists the windows. It shows the menus of the window in front, or else of the primary window. |
| Windows, Linux | the bar `kit.MenuBarOf(m)` draws: its `Node()` goes at the top of the page, and the bar is added to the World as a system so it follows the menus. On macOS it is empty and hidden. |

A shortcut runs its item once, whichever bar shows it: on macOS the system takes the keys before the window sees them. Every feature by system is in [What each system gives](07-what-each-system-gives.md).

## The World

[main.go](../../examples/12-menus/main.go)

## Try it

[12-menus](../../examples/12-menus)
