# 0275. The tray and the Dock show the menu model

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

A program on ember had no icon near the clock and nothing on its Dock icon (ember#502). The menu bar's menus had just become a plain model, `platform/menu` (decision 0273).

## Decision

- `platform.Tray` is an entity, one icon near the clock each: an icon, a template flag, a title, a tooltip and a `menu.Menu` opened by a click. `platform.AppIcon` is the program's icon in the Dock: a badge, `RequestAttention` (one bounce), and a `menu.Menu` above the system's on a right click. Both are plain Go, read by the platform as a frame begins, shown again when their version changes.
- macOS builds their menus as the menu bar does, each item then sent to a target of their own, its tag carrying its menu's owner, so a choice in one never runs an item of another. The Dock menu is the answer to `applicationDockMenu:`, added to GLFW's app delegate.
- Other systems show nothing until each has a backend. A hidden run and a capture show nothing.

## Alternatives

- A tray and a Dock as options of a window: both belong to the program, and a program without a window (`CloseOnly`) still shows its tray.
- A critical bounce, until the program is in front: a game that bounces until the user comes back is louder than a notification; one bounce asks once.
- Menus of their own for the tray and the Dock: a program would describe the same items twice, and the menu bar's builder already turns the model into AppKit's menus.

## Consequences

A program describes its menus once, for the menu bar, the tray and the Dock. A tray's menu keeps its items' shortcuts as labels; they run only from the menu bar.
