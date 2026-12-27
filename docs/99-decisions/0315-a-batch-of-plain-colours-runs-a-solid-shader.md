# 0315. A batch of plain colours runs a solid shader

- Status: Accepted
- Date: 2026-12-27
- Area: rendering
- Owner: engine

## Context

A page's window pass is paid per pixel: the html and body backgrounds, the content column and the text over them each run the 2D shader over the whole window, with blending. On the M4 at 2560×1600 a full-window layer of one plain colour costs 0.5 ms, and the Wikipedia article's backgrounds 1.5 of its 3.4 ms (#753). The whole shader samples the light picture on every pixel, lit or not, takes the UV derivatives, and branches on the shape kind, the rounded clip and the cut, all for a pixel that is one colour.

## Decision

- A batch says when every vertex of it is a plain colour (`draw.Batch.Solid`, set as the list opens and joins batches), as `Gradient` says it holds gradients and nothing else (decision 0298).
- A solid batch asking nothing else of the shader, unlit, with no rounded clip, cut, mask or mix, drawn over by alpha into a plain target, runs the solid shader: the shared header and a fragment that writes the vertex colour encoded, what the whole shader writes for such a pixel, operation for operation, so the two draw the same pixels (`gpu.shadingOf`, `solidShader`).
- The pipeline keys on the shading, as it does on the ramp shader's.

## Alternatives

- Leave the full-window layers undrawn where a later opaque one covers them: a saving on top of this one, for the pixels covered; the pixels left still pay the shader, and a page's columns rarely cover its backgrounds whole. Open for later, with the kept picture shown again at rest.
- Encode the colour in the vertex stage and interpolate it encoded: fewer operations a pixel, but a quad whose corners differ (`TrianglesColored`) would blend in encoded sRGB where the whole shader blends decoded, and the two shaders would no longer draw the same pixels.
- Skip the light read in the whole shader when the vertex is unlit: the read is uniform over a batch only when the batch is, and the branch stays on every pixel of every batch.

## Consequences

A batch of fills costs the GPU its fill and its blend, not the whole shader's reads and branches: on the M4 at 2560×1600 a full-window solid layer costs 0.29 ms instead of 0.55, and the Wikipedia article's window pass 2.48 ms instead of 3.23, its draws and binds the same (#1552). A batch holding a glyph, a shape, an image or a gradient keeps the whole shader, so a fill drawn between glyphs stays in their batch and pays as before.
