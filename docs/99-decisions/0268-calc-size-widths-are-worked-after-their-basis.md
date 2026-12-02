# 0268. calc-size() widths are worked after their basis

- Status: Superseded by [0269](0269-calc-size-is-worked-in-every-place-a-size-is-chosen.md)
- Date: 2026-12-02
- Area: api
- Owner: engine

## Context

Decision 0177 laid out `calc-size()` in the heights of block containers alone, so `width: calc-size(…)` was refused and every interpolation of a width to or from a sizing keyword failed against Chrome.

## Decision

- `width` takes `calc-size()` and interpolates through it, as `height` does.
- Layout resolves the width of the basis keyword as before (`auto`, `stretch`, `fit-content`, `min-content`, `max-content`), then works the calculation on it: an in-flow block's width, and a positioned box's, its min and max sizes clamping the result.
- Elsewhere (floats, flex and grid items, inline blocks) a `calc-size()` width is its basis keyword, its calculation left out.

## Alternatives

- A sized width resolved inside each formatting context: the same sum in every place a width is chosen, where the two places worked here carry the interpolation tests.

## Consequences

Supersedes 0177's `calc-size()` consequence for widths. `min-width` and `max-width` don't take `calc-size()` yet.
