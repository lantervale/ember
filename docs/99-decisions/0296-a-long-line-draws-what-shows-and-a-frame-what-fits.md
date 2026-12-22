# 0296. A long line draws what shows, and a frame what fits

- Status: Accepted
- Date: 2026-12-22
- Area: rendering
- Owner: engine

## Context

A line of 900,000 characters in a Document made four vertices a character, more than WebGPU's largest buffer. The buffer was refused, and submitting the frame aborted the process ([#807](https://github.com/lantervale/ember/issues/807)).

## Decision

- `ui/paint` draws a text of more than 4 kB in chunks of about 1 kB, and gives the surface those in view alone. Each is shaped as one with 32 bytes of the text on either side, so kerning, ligatures and joined letters hold across the cut.
- The renderer lays a frame's lists in buffers of at most 256 MiB, what WebGPU grants a device that asks for no more. Past it, a frame draws the lists and triangles that fit, in order, and the error goes to `errors.log` once. A recording's own buffers ([0286](0286-paint-keeps-what-it-drew-in-chunks-the-gpu-holds.md)) are held to the same limit, and its batches take what is left of the frame's uniforms.

## Alternatives

- Asking the device for larger buffers: the limit differs by GPU, and a longer line passes any.
- Splitting a frame over several buffers: hundreds of megabytes a frame for what is mostly out of view.
- Skipping glyphs out of the clip in the draw list: the whole line would still be shaped and measured each frame, and a Document without a clip would skip none.
- Cutting every text: a short one gains nothing, and drawing it whole keeps one shaping a run.

## Consequences

A long line costs what shows of it. Text under a transform of its own, vertical lines among them, is not cut, since nothing says what of it shows; past the limit it is drawn in part.
