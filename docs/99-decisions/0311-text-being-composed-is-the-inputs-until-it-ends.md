# 0311. Text being composed is the input's until it ends

- Status: Accepted
- Date: 2026-12-26
- Area: api
- Owner: engine

## Context

An input method writes Japanese, Chinese and Korean, and a dead key an accent, in two steps: text that still changes, then the finished text. ember passed on only the second, so a person typed blind in every field.

## Decision

- `in.Composition()` is the text being composed: an `input.Composition` with its `Text` and the part being converted, `From` and `To` in characters, the caret where they are equal. It holds from frame to frame until it changes, and is zero when there is none.
- The finished text comes through `in.Text()`, as before, in the frame the composition goes. A program that reads `Text()` alone changes nothing.
- `in.SetComposition(c)` is what a backend calls, and a test to play a person composing.
- The way back is internal, on the input's feed: a text field says where its caret is, so that the system puts its list of candidates there, and drops the composition when it loses the keyboard.
- The backend holds back the keys the input method uses while it composes. The program sees no Enter that only chose a word.

## Alternatives

- **Events for a composition's start, change and end, as in a browser:** the rest of the input is read as a state each frame, and a field that missed an event would show the wrong text.
- **The composed text in `Text()`, taken back when it changes:** every program that reads typed text would have to learn to erase.
- **The caret on the window, public:** only a text field knows it, and ember's fields are ui's. It can become public when a game draws a field of its own.

## Consequences

A backend that says nothing of a composition works as it did. macOS comes first; Windows and Linux each need their own.
