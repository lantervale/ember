# Keyboard

Read keys for movement and shortcuts, and typed text for names and chat. Here the hero walks with WASD or the arrows and runs while Shift is held. Enter starts naming him: what the player types goes into his name tag, Backspace removes a letter, Ctrl or Cmd with V pastes, and Enter again ends it.

![The hero walking, running, then being renamed Heron](keyboard.gif "ember · keyboard")

## Reading keys

A window's input, `win.Input()`, answers three questions about a key:

| Method | True when |
|---|---|
| `Down(key)` | the key is held |
| `Pressed(key)` | the key went down this frame |
| `Released(key)` | the key came up this frame |

A press lasts one frame, however long the key is held.

Two helpers read several keys as one value:

- `Direction(left, right, up, down)` reads four keys as a direction. It is normalised, so diagonals are no faster, and y points down, as on screen.
- `Axis(neg, pos)` reads two keys as one number: -1, 0 or 1.

## Keys are places, not letters

A key is named after where it sits on a US keyboard. `KeyW` is the key AZERTY prints Z on, so WASD walks with the same fingers on any layout.

A modifier can be read two ways:

- `KeyShift`, `KeyControl`, `KeyAlt` and `KeySuper` match the key on either side.
- `KeyLeftShift`, `KeyRightShift`, `KeyLeftControl`… match one side only.

[walk.go](../../examples/51-keyboard/walk.go)

## Reading typed text

What the player types is text, not keys. `Text()` is the characters typed this frame, as the layout and the system make them: accents and capitals included, repeated while a key is held.

So the example reads the name from `Text()`, and reads Enter and Backspace, which type nothing, as keys.

Some text is composed before it is finished: kana that become kanji, or an accent waiting for its letter. `Composition()` is that text while it changes, with `From` and `To` round the part being converted. It is not typed yet: show it at the caret, and leave it out of the name. The finished text comes through `Text()` as the composition goes. macOS fills it, and keeps from the program the keys that choose a word meanwhile; Windows, Linux and the browser do not yet.

The clipboard is on the window: `win.Clipboard()` reads its text and `win.SetClipboard(text)` writes it.

## Keeping typing out of gameplay

While the name is typed, walking stops, or every W in the name would walk the hero. The UI does the same for the game:

- `KeyboardCaptured()` is true while a UI text input has the keyboard. Every key then reads as up.
- `Captured(key)` is true for the keys a focused UI menu moves by. It takes only those; the others still reach the game. See the [Controls](../05-ui/09-walkthroughs/03-controls.md) page.

[naming.go](../../examples/51-keyboard/naming.go)

## The window

The name tag is the hero's child, so it walks with him.

[main.go](../../examples/51-keyboard/main.go)

## When a key does not arrive

`EMBER_TRACE_INPUT=1` prints every key event the windows receive. `EMBER_TRACE_KEYS=1` follows each key through its stages, to the millisecond: the system's key event and the menu item it chose (macOS), GLFW's callback, the loop waking and taking it, each frame, the keys the focused text field saw and the edit it made.

## Testing

`SetKey(key, down)` holds or lets go of a key, and `AddText(r)` types a character. `SetComposition(c)` changes the text being composed, and the zero `input.Composition` ends it. The next frame sees all of them.

## Try it

[51-keyboard](../../examples/51-keyboard)
