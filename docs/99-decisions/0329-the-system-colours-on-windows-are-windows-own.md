# 0329. The system colours on Windows are Windows' own

- Status: Accepted
- Date: 2027-01-02
- Area: ui
- Owner: engine

## Context

CSS names colours of the system: `ButtonFace`, `LinkText`, `GrayText`, `Highlight`. Ember had one table of them for every system, Chrome's on macOS ([0126](0126-an-element-is-drawn-in-the-scheme-its-color-scheme-allows.md)). Chrome on Windows has twelve others in its light scheme, and two in its dark one ([ember#2191](https://github.com/lantervale/ember/issues/2191)). Merlin ruled on 2 January 2027: "As Chrome on Windows".

## Decision

- On Windows the table has Chrome's values there (`windowsColours` in `internal/values/system.go`), as Windows is installed. macOS and Linux keep theirs.
- The selected rows of a listbox with the focus are `SelectedItem`, which they were in all but name.
- A plain link keeps its blue and its red on every system: Chrome does not take them from `LinkText` and `ActiveText`.

## Alternatives

- One table everywhere, as before: a page beside Chrome on Windows differs wherever it uses these names.
- Reading the colours from Windows as the program runs, as Chrome does: right for an owner who changed them. But a style would then change under a page already laid out. It can follow if someone asks.

## Consequences

A program that uses these names looks different on Windows and on a Mac, its buttons by one shade of grey. One that wants the same everywhere names the colour itself.
