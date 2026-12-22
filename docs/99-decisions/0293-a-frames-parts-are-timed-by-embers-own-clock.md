# 0293. A frame's parts are timed by ember's own clock

- Status: Accepted
- Date: 2026-12-22
- Area: core
- Owner: engine

## Context

Go's `time.Now` moves on Windows with the system's timer tick, half a millisecond to sixteen, so a style, a layout or a decode shorter than a tick was timed at nothing there (ember#716), and light's Performance tab showed nothing for it (light#209).

## Decision

- `clock.Now()` and `clock.Since(t)`, a package of ember's anyone may import: on Windows the time the program started plus what the performance counter counted since, elsewhere `time.Now`.
- `ui.Costs`' runs are told by it. Whatever places those runs in a frame, as light's profiler does, reads the frame's times from it too.

## Alternatives

- A clock inside ember, not exported: light places each run at its distance from its frame's start, and two clocks would put runs before the frame they ran in.
- Tests that accept a zero on Windows: the profiler would still show nothing for the parts it is there to show.
- Raising the system's timer resolution while the program runs (`timeBeginPeriod`): half a millisecond at best, for the power of every program on the machine.

## Consequences

Its times are compared with one another, not with `time.Now`'s, from which they may stand a tick apart and drift on Windows over a long run. The World's stats still read `time.Now`.
