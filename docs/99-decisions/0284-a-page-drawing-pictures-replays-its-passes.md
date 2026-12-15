# 0284. A page drawing pictures replays its passes

- Status: Accepted
- Date: 2026-12-15
- Area: rendering
- Owner: engine

## Context

Under [0051](0051-uiv2-replays-its-last-frame-when-nothing-changed.md), a still Document replays its last frame. A frame that drew a picture (a backdrop filter, a filter, a mask or a blend drawn as a GPU pass) could not be recorded: a batch showing a pass's picture held for that frame only. Such a page repainted whole on every frame. On github.com, whose header buttons have `backdrop-filter`, the whole page is a picture (light#256, ember#749).

## Decision

- A recording keeps which of the canvas's kept passes and effects the drawing used, and the passes it ended, in order. A batch reading a picture is kept when the picture is one of those passes, and when each pass's own list is one a recording would keep.
- A replay takes the same kept passes and effects again and hands the passes to the GPU, whose lists stand as the paint left them. It refuses, and the page repaints, when the canvas's pictures do not stand as they did at the recording's start: another drawing took those passes or effects this frame.
- Nothing more: the replay may give way to the rendering strategy of ember#748.

## Alternatives

- Repaint whole while a page draws a picture, as it stood: simple, but a page with one blurred button pays a full paint every frame.
- Copy each pass's list into the recording: the kept passes are left untouched while the page replays, so the copy buys nothing.

## Consequences

A still page under a backdrop filter: 57.8 → 7.6 µs and 151 → 3 allocations a frame (`BenchmarkAStillPageUnderABackdropFilter`). The GPU still renders the passes each frame. A page that is one picture and has an element moving with the clock still repaints: [0283](0283-a-page-replays-round-an-element-whose-painted-values-move.md)'s gaps open only outside every picture.
