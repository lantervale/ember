# The tray and the Dock

A program shows itself outside its windows: an icon near the clock, and its icon in the Dock. Here a forge strikes swords from either one's menu: the tray's anvil opens a menu when clicked, and a right click on the Dock icon shows a menu of the program's own above the system's. The Dock icon's badge counts the swords, and **Call me** asks for attention three seconds later, time to switch to another program.

## One menu model

Both menus are `menu.Menu`s, the model the menu bar uses: items with an action, separators, submenus, checked or greyed out. Here they share the item **Strike a sword**: choosing it in either menu runs its action once. A menu changed while it shows (an item checked, renamed, added) shows the change the next frame.

[forge.go](../../examples/14-tray-and-dock/forge.go)

## The tray

`platform.NewTray(opts…)` is an entity: added to the World its icon shows, removed it goes. A program may add several.

| Option | Setter | What it shows |
|---|---|---|
| `platform.TrayIcon(img)` | `SetIcon` | the picture, scaled to the bar's height |
| `platform.TrayTemplate()` | | the picture drawn by its alpha alone, in the bar's colour, light or dark as the system is |
| `platform.TrayTitle(text)` | `SetTitle` | text beside the icon, or alone without one: here the count of swords |
| `platform.TrayTooltip(text)` | `SetTooltip` | what the tray says when the pointer rests on it |
| `platform.TrayMenu(m)` | `SetMenu` | the menu a click opens |

macOS asks menu bar icons to be templates: drawn in black with alpha, as the anvil is.

[icon.go](../../examples/14-tray-and-dock/icon.go)

## The program's icon

`platform.NewAppIcon(opts…)` is the program's icon in the Dock, one for the program:

- `platform.Badge(text)`, `SetBadge`: a short text over the icon, as a count; `""` takes it away.
- `platform.AppIconMenu(m)`, `SetMenu`: the program's menu above the system's own on a right click.
- `RequestAttention()`: the icon bounces once, while the program isn't the one in front; in front, nothing happens.

Removing it takes away the badge and the menu ([decision 0275](../99-decisions/0275-the-tray-and-the-dock-show-the-menu-model.md)).

## Where it works

Only macOS shows a tray and a Dock icon's badge, bounce and menu for now; elsewhere they show nothing. A hidden run or a capture shows nothing either, and a test reads what the program asked from the entities: `tray.Title()`, `icon.Badge()`, `icon.TakeAttention()`. Every feature by system is in [What each system gives](07-what-each-system-gives.md).

## The World

[main.go](../../examples/14-tray-and-dock/main.go)

## Try it

[14-tray-and-dock](../../examples/14-tray-and-dock)
