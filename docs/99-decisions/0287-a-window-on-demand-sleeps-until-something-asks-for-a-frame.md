# 0287. A window on demand sleeps until something asks for a frame

- Status: Accepted
- Date: 2026-12-15
- Area: core
- Owner: engine

## Context

The desktop loop drew a frame at every refresh of the display, changed or not: a page at rest cost a quarter of a core, ticking, copying its last drawing and sending every vertex again. A browser shows a page that mostly does not change; a game moves every frame.

## Decision

- A window given `platform.FramesOnDemand()` has the loop sleep between frames once every open window draws on demand: it waits for the system's events, or until the earliest time a frame was asked for. An input event, and a frame after one with input, wakes it. Nothing ticks, draws or presents meanwhile.
- Whatever changes a window's content asks for a frame itself: `win.RequestFrame()` at once, `win.RequestFrameAt(t)` at a time, from any goroutine. A Document asks as its animations run, its caret blinks and its pictures land; a program asks when a download finished or a timer fired. A frame nobody asked for never comes.
- A game asks nothing and keeps the continuous loop: the option is off by default. A capture draws every frame, since its scripts play by frame; a hidden run sleeps like a visible one, so a test drives the same loop as the user, and keeps EMBER_HIDDEN_FPS as a floor between the frames asked for: a wake ends the sleep, never the pace. A request made while a frame runs wakes nothing: the loop takes it as it decides its sleep; only one made while it sleeps posts an event.

## Alternatives

- **On demand by default for a window that shows only Documents:** every tool would speed up at once, but a program counting on a tick every frame would stall. A window option, on in light, was chosen.
- **A fallback frame every second, in case something forgot to ask:** it would hide a missed request as a late frame instead of a test that waits for a frame that never comes.
- **Hidden runs keeping their pace:** WPT and the pixel suites would never exercise the sleeping loop.

## Consequences

A page at rest costs nothing. Code that relied on the loop always turning must ask for its frames; the World's clock stands still while the loop sleeps, capped by its MaxDelta as the loop wakes.
