# 0291. A gradient is one quad reading a ramp of its colours

- Status: Accepted
- Date: 2026-12-16
- Area: rendering
- Owner: engine

## Context

A CSS gradient was cut on the CPU into bands of triangles, twelve an interval between two stops, their colours blended by the GPU in linear light: thousands of vertices a page of gradients, sent again on every rebuild, and bands that only approximate Chrome's blending in encoded sRGB. Phase 2 of the rendering strategy (#748, #753) wants the GPU data cheap.

## Decision

- A gradient is one quad, whatever its kind (linear, radial, conic), its line in the vertex (`draw.List.GradientRamp`: the UV is the pixel in the gradient's space, Shape the line, Extra the ramp's width), so a kept chunk replays it as any quad.
- Its colours are a ramp: a picture one texel high of the gradient from the start of its line to its end, two texels a device pixel of the line (8,192 at most), blended between stops in encoded sRGB, premultiplied, and filtered as stored (decision 0056), so the GPU blends two texels as Chrome blends the gradient and a hard stop turns within half a pixel.
- The fragment shader finds where the line lies under the pixel (its projection, its distance in radii, its turn) and reads the ramp there, at the texel centres.
- Ramps are shared by their stops and width across every Document (`ui/paint/ramp.go`), let go all at once past a cap; the GPU holds a ramp while the program does (decision 0100).

## Alternatives

- Bands cut on the CPU, as before: a gradient costs vertices by its stops and the bands' colours blend in linear light.
- The stops in a uniform or storage buffer the shader interpolates: exact, but a buffer a gradient breaks the batches, and every gradient kind needs its own placing in the shader; a ramp keeps the batches and the placing on the CPU.
- A ramp of a fixed width: a hard stop on a long line softens over several pixels.
- Fewer or more texels a pixel: measured on the two gradient pixel pages against Chrome, half a texel a pixel is further than the bands were (0.0027 on the transformed page, over its threshold), one texel about the same (0.0006 and 0.0023), two closer (0.00057 and 0.0021), four no closer; a smooth gradient shows no banding at any width, since the texels lie on its own line, and only hard stops and the kinks at stops soften with fewer texels.

## Consequences

A page of gradients sends a quad each (the gradients pixel page: 6,767 vertices to 132) and is nearer Chrome than the bands were on both gradient pixel pages; a ramp costs 8 bytes a device pixel of its line, 32 KB at most, kept while the program draws it. A gradient takes an image slot of its batch, so a page of many distinct gradients has more batches than one of solid colours.
