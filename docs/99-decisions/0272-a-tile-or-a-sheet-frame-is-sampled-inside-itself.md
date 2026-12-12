# 0272. A tile or a sheet frame is sampled inside itself

- Status: Accepted
- Date: 2026-12-12
- Area: rendering
- Owner: engine

## Context

A tile or a sprite's frame is a region of a bigger picture. Drawn at a sub-pixel position or at a zoom that isn't whole, a smooth picture's pixels at its edge blended in the texel past it, and a pixelated one could pick it at a tie: a tile with a clear top under a bright one showed a line of the bright one (ember#254, found in Lantervale's demo room).

## Decision

- `draw.List.RegionImage` and `RegionImageCorners` draw as `Image` and `ImageCorners`, with the bounds of their UV, brought in by half a texel, on the vertex; the GPU clamps the UV inside them before it samples. A region narrower than a texel is held at its middle.
- twod's sprites (a frame, a region or a whole picture) and its tiles, flipped or not, draw through them. A repeating picture wraps, so it is drawn as `Image`.
- `Image`, `SmoothImage` and everything ui draws are unchanged: Chrome's pictures are not regions of a sheet.

## Alternatives

- Padding each tile in its picture by a copy of its edge (extrusion): every game's tilesets change on load, and a frame cut by `Strip` or `Region` moves.
- Insetting the quad's UV by half a texel: the picture shrinks by a texel and shifts at every scale.
- Snapping cameras to whole pixels in the engine: hides it for the camera only, and a game's own sub-pixel motion still shows it.

## Consequences

A tile or a frame shows nothing of its neighbours at any offset or scale. Its edge texel is stretched over the last half texel instead of blended with the next, and each image vertex carries its bounds, a few comparisons more per pixel.
