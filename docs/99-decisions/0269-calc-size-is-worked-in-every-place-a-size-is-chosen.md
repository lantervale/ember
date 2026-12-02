# 0269. calc-size() is worked in every place a size is chosen

- Status: Accepted
- Date: 2026-12-02
- Area: api
- Owner: engine

## Context

Decision 0268 worked a `calc-size()` width in in-flow blocks and positioned boxes alone, other boxes laying it out as its basis keyword, and 0177 read a calculation that isn't a line through `size` as the line through its values at 0 and 1. Merlin ruled on it (#474): all places or none.

## Decision

- `width`, `height`, their min and max, `block-size`, `inline-size` and `flex-basis` take `calc-size()`, and interpolate and compose through it.
- Wherever layout chooses a size, it resolves the basis keyword as it would alone, then works the calculation on it: in-flow blocks, floats, inline blocks, positioned boxes, flex items (main and cross size, and `flex-basis`, which alone takes `content` as a basis), grid items (their size in their area, their contribution to their tracks and the height their rows measure), and min and max sizes (an `auto` basis is the smallest box, its padding and border; a content keyword, `calc-size()` or not, limits every box).
- A calculation that is no line through `size` (`min(size, 100px)`, `clamp()`) is kept whole, `size` a term layout answers with the basis's size.
- A table cell's `calc-size()` height is laid out as its keyword, as Chrome does.

## Alternatives

- One place, as 0268 had it: a page's `calc-size()` laid out one way in a block and another in a flex or grid item.
- The line through 0 and 1, as 0177 had it: `min(size, 100px)` wider than 100px.

## Consequences

Supersedes 0268, and 0177's `calc-size()` consequence. Each place has its test against Chrome; docs/05-ui/10-missing.md lists no `calc-size()` gap.
