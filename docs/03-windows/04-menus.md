# Menus

A notes window with its own menus: File, Edit and View. On macOS they show in the top bar, after the program's own menu; on Windows and Linux the same menus are a bar at the top of the window. File's New empties the note, and Save stays greyed out until the note changes. Edit holds Undo, Cut, Copy, Paste and the rest, plus the program's own Find. View's Wrap checks and unchecks itself. Help holds About, which a Mac shows in the program's own menu.

## One description of the menus

The menus are described once, with `platform/menu`. That is plain Go: it draws nothing, and each platform shows it its own way.

- `menu.New` holds the bar's menus; `menu.Submenu("File", items…)` is one menu.
- `menu.NewItem(title, options…)` is an item. Its options are `menu.Shortcut(key, menu.Primary)`, `menu.Action(fn)`, `menu.Disabled()` and `menu.Checked()`.
- `menu.KeyToWindow()` is an option too: the item shows its shortcut and leaves the key to the window, on every system. Without it a menu keeps the key, and on macOS nothing in the window hears it. A browser needs that: its page hears Command-F first and may keep it, and the browser opens its own search, from the key, where the page did not. The program runs the command from the key itself; `menu.Action` runs when the item is chosen from the menu. While the item is greyed out, macOS keeps its key and nothing hears it.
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

## About

`menu.WithRole(menu.About)` marks the item that says what the program is, with the program's own action:

```go
menu.NewItem("About Notes", menu.WithRole(menu.About), menu.Action(openAbout))
```

| System | About |
|---|---|
| macOS | the first item of the program's own menu, in place of the standard one, and no longer in the menu the program put it in. A menu that held nothing else does not show. |
| Windows, Linux | an item like any other, in the menu the program put it in: Help, by custom |

With no action, macOS opens its standard panel, the program's name and version, and the bar in the window shows the item greyed out. A program with no such item has the standard About on macOS and none elsewhere.

## Where it works

The window gets its menus with `platform.Menus(m)`. `win.SetMenus` changes them while it runs.

| System | Where |
|---|---|
| macOS | the top bar, between the program's own menu (About, Hide, Quit) and Window, which lists the windows. It shows the menus of the window in front, or else of the primary window. |
| Windows, Linux | the bar `kit.MenuBarOf(m)` draws: its `Node()` goes at the top of the page, and the bar is added to the World as a system so it follows the menus. On macOS it is empty and hidden. |

A shortcut runs its item once, whichever bar shows it: on macOS the system takes the keys before the window sees them, but those of an item with `menu.KeyToWindow()`. Every feature by system is in [What each system gives](07-what-each-system-gives.md).

## A menu at the pointer

A context menu of the system's own pops up where the program says: `win.PopUpMenu(items, at)` takes the same items, `menu.Icon(img)` among their options, and the menu's top-left corner in the window's points. It shows between this frame and the next, then the chosen item's action runs and the World emits `platform.PopUpMenuClosed`, its `Item` nil when the user dismissed the menu ([decision 0292](../99-decisions/0292-a-window-pops-up-the-systems-own-menu-between-frames.md)).

| System | A menu at the pointer |
|---|---|
| macOS | the system's own menu, icons shown |
| Windows | the system's own menu, the shortcut written after the title; no icons yet |
| Linux, the web | none: `PopUpMenu` is false, and the program draws its own |

A hidden run and a capture pop up nothing either.

Over text the user selected, `win.PopUpMenu(items, at, platform.SelectedText(text))` has macOS add its own items round the program's, as it does in its text views: Look Up and Translate first, Share and the user's Services last. The system carries them out: `PopUpMenuClosed` then comes with a nil `Item`, as for a menu dismissed ([decision 0294](../99-decisions/0294-the-systems-items-on-text-come-from-a-text-view.md)). Windows has no such items, and shows the program's alone.

## The World

[main.go](../../examples/12-menus/main.go)

## Try it

[12-menus](../../examples/12-menus)
