# 0292. A window pops up the system's own menu between frames

- Status: Accepted
- Date: 2026-12-17
- Area: api
- Owner: engine

## Context

A program wants a context menu at the pointer that looks and behaves as the system's own: macOS's NSMenu, Win32's menu. Both run a loop of their own until the user chooses or dismisses, holding the thread that asked; the World asks from inside a frame, in a system's Update.

## Decision

- `win.PopUpMenu(items, at)` takes the items of the menu model (`platform/menu`: title, shortcut shown, `menu.Icon`, disabled, checked, separator, submenu) and the top-left corner in the window's points. It reports whether the system shows it: true on macOS and Windows, false on Linux, the web, a hidden run, a capture or a window not open, where the program draws its own.
- The menu shows between frames, never inside one: the loop shows each menu asked during the frame before the next begins, and the system's menu loop holds ember's loop meanwhile, as the system's menus do.
- As the next frame begins, the chosen item's action runs and the World emits `platform.PopUpMenuClosed` with the window and the item, nil when the user dismissed the menu. AppKit's choice wakes a loop drawing on demand.
- After the menu closes, the window's input lets go of the modifiers and mouse buttons the system no longer has down, read raw past a focused field's capture: the menu took their release.

## Alternatives

- **Showing the menu at once, inside the frame that asks:** the World would stop mid-frame for as long as the menu shows, its systems half run.
- **The chosen item only as an action, no event:** a program that styles the element the menu opened on could not tell a dismissal.
- **Drawing the menu in ui everywhere:** it would never look or behave as the system's; ui's own menus stay for the systems that have none.

## Consequences

Icons show on macOS only for now. The system's own items over selected text (Look Up, Translate, Share, Services) are a follow-up, #828.
