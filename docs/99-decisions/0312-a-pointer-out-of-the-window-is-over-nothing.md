# 0312. A pointer out of the window is over nothing

- Status: Accepted
- Date: 2026-12-26
- Area: api
- Owner: engine

## Context

The input kept the pointer's last place when it left the window, near an edge, as if it were still there. What it last hovered stayed lit, and a web page in light heard no `mouseleave`. On macOS the same happened to a window behind another app, as the system tells of the pointer in the active window alone.

## Decision

- `in.PointerInside()` is whether the pointer is in the window, read once a frame with the rest of the input. `in.Mouse()` keeps the last place.
- The UI and every `twod.Canvas` hold a pointer out of the window over nothing.
- While a button is held, and in the frame it is let go, the pointer is still the window's: `Mouse()` follows it past the edge, and a drag goes on.
- On macOS only the active window reacts to the pointer (Merlin, 26 December 2026). When it is active again, what is under the pointer lights up without a move. Elsewhere, ember follows what the system says of each window.
- The wheel still scrolls a window behind, where the pointer is, as macOS does. What is under it is not lit and hears no hover event, and a number field keeps its value.
- `in.SetPointerInside(on)` is what a backend calls, and a test. `in.SetMouse` puts the pointer in the window.

## Alternatives

- **A place far away in `Mouse()`:** a browser gives a page the last place with its `mouseleave`, and `MouseDelta()` would jump.
- **Any visible window reacts:** ember would track the pointer itself on macOS, and games and apps would react in the background. It can come later with the same names.
- **An event for the leaving:** the input is read as a state each frame, and a program that wants the change compares two.

## Consequences

A program that never asks sees one change: its UI lets go of what it hovered. A game that reads `Mouse()` alone works as it did.
