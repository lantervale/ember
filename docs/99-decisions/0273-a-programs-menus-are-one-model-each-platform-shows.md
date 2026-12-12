# 0273. A program's menus are one model each platform shows

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

A program needs menus of its own (#498): a Mac user looks for them in the top bar, where AppKit takes their shortcuts before GLFW sees the keys, and on Windows and Linux they belong in the window.

## Decision

- One plain-Go model, `platform/menu`: menus of items with a title, a shortcut (`Primary` is Command or Control), an action, disabled and checked, separators and submenus, and a `Version` that rises when anything changes. The model owns every shortcut.
- A window carries its menus, `platform.Menus(m)`. On macOS ember builds the whole bar itself (GLFW's turned off): the program's menu, the menus of the window in front, Window. A chosen item runs once on the next frame, through `Item.Activate`.
- Elsewhere `kit.MenuBarOf(m)` draws the same model in the window, as a system that follows its `Version`. On macOS it is hidden, so no shortcut runs twice.
- The standard Edit menu is the model's (`menu.Bar`): its items carry a role. A program's Edit menu adds to it; without one, Edit goes after File. On macOS a role without an action presses its chord into the window in front, for ember's text fields.

## Alternatives

- Adding to GLFW's default bar: GLFW gives no way to.
- Kit's menu bar in the window on macOS too: no system bar, where a Mac user looks first.
- AppKit's own `undo:`, `copy:`… for Edit: ember's text fields are no AppKit responders, so nothing would answer.
- A program's Edit menu replacing the standard one whole: light, the first user, lost Undo and Paste by adding Find (light#117).

## Consequences

One model, shown by the macOS bar and the bar in the window, and next by the tray and the Dock (#502). With GLFW's bar off, ember makes the program a regular app itself. In the window's bar, a standard Edit item clicked edits the text field the menu took the focus from (#519).
