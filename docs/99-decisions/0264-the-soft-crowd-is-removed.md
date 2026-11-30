# 0264. The soft crowd is removed

- Status: Accepted
- Date: 2026-11-30
- Area: core
- Owner: engine

## Context

The soft crowd ([0028](0028-a-soft-crowd-spreads-by-density.md), [0074](0074-a-soft-crowd-never-stacks-on-one-point.md), [0079](0079-a-soft-crowd-presses-body-against-body.md)) let a horde of hundreds or thousands press round its target without jamming. It was built for one game's horde, Lantervale's. Once it was documented on its own page, Merlin judged its interface and decided: "remove the crowd in fact, it is very specific".

Its interface was too narrow for an engine:

- one number, `Soft(push)`, said both whether a body is soft and how fast it is pushed apart;
- groups were ignored inside it: every soft body kept apart from every other;
- it never made way: a plain body moving into it stopped there;
- it took no settings: how tight it packed and how many neighbours each body watched were constants.

## Decision

- `collide.Soft`, `Body.Soft` and `Body.SetSoft` are removed, with the crowd behind them. Every body is solid to the bodies it collides with.
- Bodies, solids, triggers, queries and the tracker behave as they did for bodies that weren't soft.
- A crowd is the game's for now. The engine's next one, if any, is designed afresh from what games need, not grown from this one. 0028, 0074 and 0079 stay as the record of what was tried.

## Alternatives

- Keep it and widen its interface (a separate rate, groups, a body it parts for, settings): building that for one game, its only user, before a second one asks, is the specificity that is the problem.
- Keep it unused: code nobody runs drifts from the engine round it.

## Consequences

A horde of bodies that collide with each other jams, as before 0028; a game passes its monsters through each other with `CollidesWith`, or keeps them apart itself. bench2d's 20k scene now moves plain bodies that stop at each other.
