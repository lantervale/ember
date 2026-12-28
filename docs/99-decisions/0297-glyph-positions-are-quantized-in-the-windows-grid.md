# 0297. Glyph positions are quantized in the window's grid

- Status: Accepted
- Date: 2026-12-22
- Area: rendering
- Owner: engine

## Context

A glyph is drawn 1:1 from its atlas, so its quad must start on a whole cell of a grid and its raster carry the phase within the cell (four a cell). The grid was the drawing list's own: cells of a half point of the list's space, from the list's origin. At a whole scale and a whole offset that grid is the window's; under a Document zoom of 75% or 130%, or a CSS transform with an origin off the grid, it is not. A frame kept and placed by a whole number of device pixels ([0286](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md)) then drew its glyphs up to a quarter of a pixel from where a whole paint at that place put them, and the kept-frame check had to skip placed frames there (ember#792). Chrome quantizes glyph positions in device space: a translation by whole pixels never changes a glyph's pixels.

## Decision

- The grid is the window's: `oversample` cells a point of the window, however the list's transform scales and moves the text. The list works it out from its transform (`lineGrid`), for an upright frame moved or scaled as for one turned a quarter, which it did already.
- Amended 26 December 2026 (ember#953): a frame turned by less than a quarter meets no pixel grid. Its glyphs are quantized from the line's own start, not the list's origin, so a line drawn again elsewhere, as a placed chunk's is after a scroll, is the same line moved; a scroll is no whole number of the grid's cells under a scale, and quantizing from the origin moved its glyphs by a fifth of a pixel.
- Amended 28 December 2026 (ember#610): the step is a quarter of a pixel of the window, Skia's, and no longer always a quarter of a cell. At two pixels a point a cell is a pixel and nothing changes. At one, a cell is half a pixel and ember placed a glyph to the eighth, so a text split over two elements, whose second part starts up to 1/64 of a pixel off the one-element text (a run's width is rounded up to it, as Blink's), crossed twice as many steps as in Chrome and drew other pixels than its reference.
- A font is still rasterized larger when the transform enlarges it, and never smaller: a glyph the grid does not divide exactly is scaled onto it by a hair, as a size between two kept ones was.
- At a whole scale with a whole origin nothing changes: the two grids are one.

## Alternatives

- **Rasterizing at the device size at every scale,** as Chrome does: a font per zoom step, more atlases, and a different look at 75% to compare against Chrome on its own; the grid alone settles the placed frames, which is what [0286](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md) needs.
- **Snapping the placement to the list's grid instead:** a scroll in device pixels would then jump by fractions of a point at a zoom, visible as judder.

## Consequences

Text under a fractional zoom or a translated transform lands on the window's pixels, as Chrome's, and a frame placed by whole pixels is drawn as a whole paint at the place; the kept-frame check holds placed frames there too (ember#953). The ember pixel pages against Chrome do not move at 100%.
