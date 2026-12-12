# Pointer lock

A camera turned by the mouse needs a pointer with no edge: one that hides, stays in the window, and goes on moving after the screen's edge would have stopped it. A window locks the pointer for that. Here an eye stands in a ring of coloured cubes: a click locks the pointer and the mouse turns the eye, round and round; Escape gives the pointer back.

![The eye turning past one cube after another as the mouse moves, far past the window's edge](pointer-lock.gif "ember · pointer lock")

## Locking and giving back

`win.LockPointer()` locks the pointer:

- it hides and stays in the window;
- `in.MouseDelta()` is how far the mouse moved this frame, with no edge to stop it;
- the window's ui sees no pointer: nothing hovers, and a click presses nothing.

`win.UnlockPointer()` gives it back, where it was when locked. The program decides when, as Escape does here. `win.PointerLocked()` and the input's `PointerLocked()` say whether it is held ([decision 0276](../99-decisions/0276-a-locked-pointer-is-the-windows-and-reads-by-deltas.md)).

The system gives it back too, when the window loses the focus, as the user switches to another program. Then the World emits `platform.PointerUnlocked` as the next frame begins, so the program can say so, as the hint here does. A pointer the program gives back itself emits nothing, and when the program ends the system shows the pointer again.

Only a focused window locks. The frame after a lock or a release reads no movement, whatever jump the pointer made.

[look.go](../../examples/53-pointer-lock/look.go)

## Where it works

| | Pointer lock |
|---|---|
| macOS | The pointer hidden and held, its movement read from the system's mouse events. |
| Windows, Linux, the web | Not yet: `LockPointer` leaves the pointer free, and `PointerLocked()` stays false. |

A capture or a hidden run never takes the user's mouse: the window reads as locked and turns with the scripted mouse, but the real pointer stays free.

## Testing

Without a backend, as in a test, `LockPointer` locks for the test: `SetMouse` then moves the pointer by as much as it likes, past any edge, and `SetFocused(false)` stands for the user switching away.

[main.go](../../examples/53-pointer-lock/main.go)

## Try it

[53-pointer-lock](../../examples/53-pointer-lock)
