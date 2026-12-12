# 0274. A program keeps the display awake while it holds a request

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

A game played with a gamepad touches neither keyboard nor mouse, so the display dimmed and slept in the middle of play (ember#501).

## Decision

- `platform.KeepAwake` is an entity, plain Go: `NewKeepAwake(reason)` is held, `SetHeld` lets it go and holds it again. The display stays awake while one is held in the World and the program has a window.
- macOS holds an IOKit assertion that keeps the display from sleeping while the user is idle, named by the request's reason; it is given back when none is held, the last window closes, or the process ends, which the system does itself however the process ends.
- Other systems change nothing until each has a backend. A test, a hidden run and a capture ask nothing.

## Alternatives

- A window option: a program that keeps the display awake for a cutscene and not in its menus would set it on each window, and the request belongs to the program, not a window.
- Keeping the system awake as well (`PreventUserIdleSystemSleep`): a display left on keeps the machine from sleeping too while it is used, and a game has no reason to run with the display off.
- Posting user activity every few seconds (`UpdateSystemActivity`): a timer for what one assertion says.

## Consequences

A game holds the display awake while played and gives it back in its menus. The display still sleeps when the user closes the lid or asks the system to sleep.
