# 0326. The pointer hits by a whole CSS pixel everywhere

- Status: Accepted
- Date: 2026-12-29
- Area: rendering
- Owner: engine

## Context

Decision 0219 had a point hit a turned or scaled box by the pixel right and down of it, as Chrome does, and any other box by the point itself. Three things came out unlike Chrome's:

- A box that starts between two pixels, at 20.5, was missed at 20. Chrome hits it there, and at 19.75.
- What cuts a box, `overflow: hidden` say, was asked with the point where the box was asked with the pixel. In a page scaled down to a tenth, a pixel covers ten of the page's.
- The walk that passes over boxes away from the pointer also went by the point, one unit of the box's own space to spare. A turned or shrunken box within the pixel could be passed over, though a walk of every box hit it.

Chrome was asked with `elementFromPoint` and with its own mouse, at one, one and a half, two and three device pixels a point: the pixel is always one of CSS.

## Decision

A point hits a box, and shows through what cuts it, when the CSS pixel right and down of it overlaps the box, whatever the transform and the screen's scale. An empty box is never hit. The walk passes over a box only when that whole pixel, taken into the box's space, misses its ink.

## Alternatives

- Rounding the pointer to a whole pixel first: Chrome doesn't, a box from 20 is hit at 19.25 and not at 19.
- A device pixel: Chrome's stays one of CSS on a screen of two or three a point.

## Consequences

- With the pointer between two pixels, as a trackpad gives on a dense screen, a box is hit up to a pixel before its left and top edges. Where the pixel reaches two neighbours, the one painted last is hit.
- A rounded corner and the outline of a `clip-path` are still asked with the point.
