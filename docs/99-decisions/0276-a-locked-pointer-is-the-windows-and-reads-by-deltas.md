# 0276. A locked pointer is the window's and reads by deltas

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

A camera turned by the mouse needs the pointer hidden and unbounded. In ember the cursor stopped at the screen's edge and left the window, so a first-person or twin-stick camera could not be built.

## Decision

- The window locks the pointer: `win.LockPointer()` and `win.UnlockPointer()`, read by `win.PointerLocked()` and the input's `PointerLocked()`. A locked pointer is hidden, held in the window, and read by `MouseDelta`, with no edge; the frame after a lock or a release reads no movement.
- The program gives the pointer back, on Escape or as it opens a menu; ember never does on a key of its own. The system takes it back when the window loses the focus, and the World then emits `platform.PointerUnlocked` as a frame begins. Only a focused window locks.
- The ui sees no pointer while it is locked: nothing hovers and nothing is pressed, while keys still reach it.
- On macOS it is GLFW's disabled cursor, which gives the pointer back where it was. Elsewhere the window is no `platform.PointerLocker` for now, and the pointer stays free; a capture or a hidden run reads as locked but never takes the user's mouse.

## Alternatives

- **A cursor mode among the cursor shapes** (`SetCursor(CursorLocked)`): one setter fewer, but a shape and a hold are different things, and the ui sets shapes as it hovers.
- **Escape giving the pointer back by itself, as browsers do:** a game that uses Escape for its own menu would fight it.
- **A raw-motion delta apart from `MouseDelta`:** a second way to read the same movement; the locked pointer's position already goes on past every edge.

## Consequences

A first-person camera reads `MouseDelta` while `PointerLocked`, and nothing else changes for a program that never locks. Windows, Linux and the web are left for later issues.
