# 0270. A file dialog answers in a later frame

- Status: Accepted
- Date: 2026-12-12
- Area: core
- Owner: engine

## Context

A program on ember could not ask the user for a file, nor be handed one by the system: light could not open a page from disk or answer a link, and the tools had no file picker. AppKit's panels can run their own modal loop, which would stop the World's frames for as long as the user takes.

## Decision

- A dialog is a value, `platform.NewOpenDialog(opts…)` or `platform.NewSaveDialog(opts…)`, asked over a window with `win.Ask(dialog)`. It never holds the program's frames: on macOS it is a sheet begun with a completion handler, and its answer comes as a `platform.DialogAnswered` event as a later frame begins, with no path for a cancel.
- Where nothing can show a dialog (another system for now, a capture, a hidden run), it is answered with no path at once, so a program never waits forever. Without a backend, as in a test, it waits for `dialog.Answer`.
- Files and links the system hands the program come as `platform.FilesOpened` and `platform.LinkOpened` as a frame begins, those it was started with on its first frame: the runner teaches AppKit's application delegate `application:openURLs:` right after GLFW starts AppKit, before AppKit finishes launching.
- The API is plain Go beside the window; the AppKit code is in `platform/desktop`'s `_darwin.go` files, the other systems' files doing nothing and saying so.

## Alternatives

- **A call that returns the paths:** the shortest code for a program, but it runs AppKit's modal loop and stops every frame and system behind it.
- **A callback on the dialog:** reads well beside the button, but runs outside the World's frame, where the program cannot safely change its entities.
- **A program-wide open handler set before the World starts:** catches the launch files too, but a second way to read what events already carry.

## Consequences

A program reads a dialog's answer as it reads any other event, and can ask several at once. Windows and Linux dialogs, and files opened from their systems, are left for later issues: there, a program gets no path, never a crash.
