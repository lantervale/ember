# 0283. A page replays round an element whose painted values move

- Status: Superseded by [0286](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md)
- Date: 2026-12-15
- Area: rendering
- Owner: engine

## Context

Under [0052](0052-uiv2-paints-live-parts-over-a-replayed-frame.md), a frame where a transition or an animation ran repainted the whole page. A page at rest with one small infinite animation, as en.wikipedia.org's pulsating dot (opacity and transform), repainted whole on every frame, forever: 1.2 ms of paint a frame and some 24 MB allocated a second (ember#734). Chrome repaints only the dot.

## Decision

- An element whose transitions or animations move only what it shows (`Transitions.Moving`: opacity, transform, filter, colours, the painted longhands) and that is a stacking context of its own outside every picture is painted in a gap of its own (`paint.Frame.Moving`), as a stacking context holding a live part in a picture is under [0166](0166-a-page-replays-round-its-covered-live-parts-and-a-framed-list-shows-over-the-window.md).
- A frame where only such elements moved replays the page round their gaps, each drawn again whole with what it shows now ("ui replays round live").
- The page repaints as before when a transition starts or stops, when one moves something Style holds, when a scroll glides, and when a moving element got no gap: a pseudo stacking context, one inside a filter's, a mask's or a group's picture, or one the paint culled.

## Alternatives

- Repaint whole while anything animates (as it stood): simple, but a page with one pulsing dot costs a full paint every frame.
- Draw the moving element on top of a replay, as a caret: wrong wherever something is painted over it.

## Consequences

en.wikipedia.org at rest on the replay of a recording: paint 1.23 → 0.07 ms a frame, CPU 450 → 364 ms a second at 120 frames a second. What is left is mostly the frame's upload to the GPU. A moving element scrolled out of view still repaints the page each frame.
