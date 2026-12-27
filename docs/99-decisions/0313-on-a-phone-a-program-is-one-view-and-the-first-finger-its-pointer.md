# 0313. On a phone a program is one view, and the first finger its pointer

- Status: Accepted
- Date: 2026-12-27
- Area: core
- Owner: engine

## Context

Merlin wants ember on iOS and Android. GLFW, which opens the windows of a desktop, knows neither. A phone has one full-screen window, no pointer, and a system that starts and stops the program as it likes.

## Decision

- Each phone system has a platform of its own beside `platform/desktop` and `platform/web`: `platform/ios` is written on UIKit. `ember.New()` takes it from `GOOS`, so a program's `main` is the same everywhere.
- The primary window is the app's one view, as large as the screen whatever size the program asked for.
- Every finger is a touch in points (`input.Touchscreen`). The first one down is also the pointer, with its left button; when it lifts, the pointer leaves the window (0312).
- A touch the system takes back, for a swipe to another app, lets the button go outside the window: nothing is clicked.
- In the background the World stands still, and time does not pass for it.
- The system's run loop holds the program: nothing after `Run` is reached.

## Alternatives

- **SDL or another library that has phones:** a second window library, in C, for one view and its touches. ember needs a small part of it.
- **`golang.org/x/mobile`:** its app draws through OpenGL ES and has its own event loop, and ember draws through Metal.
- **Touches only, no pointer:** every widget and every game made for a mouse would have to be written again.

## Consequences

What works with one mouse button works by touch at once. What needs hovering, a right button or a wheel has no gesture yet, scrolling a page included.
