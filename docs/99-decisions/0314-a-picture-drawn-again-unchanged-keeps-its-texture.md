# 0314. A picture drawn again unchanged keeps its texture

- Status: Accepted
- Date: 2026-12-27
- Area: rendering
- Owner: engine

## Context

A page replays its last frame when nothing changed ([0286](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md)), its pictures' passes with it ([0284](0284-a-page-drawing-pictures-replays-its-passes.md)): the GPU draws each pass into its texture again and runs its effects again, every frame. On github.com, three buttons with a `backdrop-filter` cost ten offscreen passes a frame, 4.5 ms of GPU time on the M4, while the pointer moved over something else (ember#753).

## Decision

- A pass's texture holds a stamp of what it drew: the list and its version, the pass's size, the pictures and images the list reads at their versions, and the effects at theirs. A list's version counts the times it was emptied, an effect's the changes to it, a pass's the times it was drawn.
- A pass whose stamp is the one its texture was drawn with is left as it is, its effects too; `Stats.PassesKept2D` counts them.
- A pass that reads a recording by reference, a lit batch or a light's glow is drawn every frame: what it shows changes under it.

## Alternatives

- Hash the list's vertices to catch a drawing emptied and drawn the same: a game's picture is redrawn each frame, and the hash costs on every frame what it spares on the still ones. The version catches a replay, which is what a page does.
- Keep the backdrop filter's result on the paint side, by not cutting the page's picture at each filtered element: a larger change to how a backdrop is taken, open for later.

## Consequences

A still page with pictures costs the GPU its window pass alone. An effect reading the clock through its `Time` uniform is frozen on a kept pass, as a replayed list's time already is.
