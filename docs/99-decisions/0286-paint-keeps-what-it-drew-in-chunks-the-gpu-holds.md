# 0286. Paint keeps what it drew in chunks the GPU holds

- Status: Accepted
- Date: 2026-12-15
- Area: rendering
- Owner: engine

## Context

A Document keeps its last frame as one flat copy of its vertices and replays it whole ([0051](0051-uiv2-replays-its-last-frame-when-nothing-changed.md)), with a gap cut for each case found since: a caret ([0052](0052-uiv2-paints-live-parts-over-a-replayed-frame.md)), a covered part ([0166](0166-a-page-replays-round-its-covered-live-parts-and-a-framed-list-shows-over-the-window.md)), a moving element ([0283](0283-a-page-replays-round-an-element-whose-painted-values-move.md)), a page drawing pictures ([0284](0284-a-page-drawing-pictures-replays-its-passes.md), ember#750). Everything else repaints the whole visible page and sends every vertex to the GPU again: a scroll frame of the long page costs 2.6 ms and 10,000 vertices, a pointer frame 4.7 ms, and the GPU work of a frame does not depend on what changed (ember#748).

## Decision

- Paint cuts a Document's drawing into chunks: one per stacking context, one for what a scroller scrolls, one per slab of a long flow. A chunk is a range of drawing in its own space, kept on the GPU in a buffer range of its own, uploaded once when it is built. A frame's list holds, in paint order, its own drawing and references to chunks, each with a placement: a translation (then a 2D transform), an opacity and the clip it shows through, applied by the GPU.
- A change rebuilds only the chunks it lands in: css tells paint the elements it restyled, layout the boxes it moved. The others draw from what the GPU already holds, nothing uploaded. A scroll, a `transform` or an `opacity` change moves a placement alone: no paint, no upload. A scrolled chunk is built one screen ahead of the view on each side; a scroll past that rebuilds it. A scroll placement is snapped to device pixels, as Chrome's compositor snaps, so glyphs keep the phase the paint drew them at. A whole paint did not snap the viewport's scroll before, but snapped each box edge and glyph origin it drew to device pixels, so a page of text under a fractional scroll drew the same pixels either way (a capture at 37.3 points is byte-identical before and after). From the scroll placement on, paint snaps the scroll itself, so a frame placed and a frame painted at the same scroll agree whatever they draw. An element's own scroll is applied as it is, as before.
- A pass (a filter, a mask, a blend, a backdrop) is a composition of chunks too, and its texture is kept while its chunks and their placements stand; an animation inside a page that is one picture rebuilds its own chunk and re-renders the pass on the GPU, with no paint of the page.
- A chunk moved by its own `transform` may stand between two pixels. Its text keeps the part of a pixel it was painted at, as in a layer Chrome moves, where a whole paint would draw it on the nearest half: up to half a pixel apart while it moves. The check allows that much in such a frame, and in no other (ember#1959).
- A sticky box under a scale is held back by parts of a pixel as the page scrolls. It is drawn again there, not placed, so its text stands where a whole paint has it (ember#1952).
- A box that stands while the page scrolls, sticky or fixed, is not placed when a clip round it scrolls away with the page: the frame is painted (ember#1959).
- A whole paint stays the reference: `EMBER_UI_KEPT=check` flattens a frame's composition and compares it with a whole paint, vertex for vertex, and `=off` paints whole. The kept chunks replace the replay rules of 0051, 0052, 0166, 0283 and 0284 as the pull requests of ember#753 land, each superseded then.
- The GPU data gets cheaper after: an instance per rectangle or glyph in place of four 68-byte vertices and six indices, gradients computed in the shader, a new glyph sent as its own rectangle of the atlas.

## Alternatives

- Painted texture tiles moved by the compositor, as Chrome: cheaper still on a very heavy page, but far more memory, blurred or repainted on every zoom, and ember already draws shapes and glyphs on the GPU, so kept geometry is the cheaper form (Merlin's ruling on ember#748).
- One more gap per case, as 0052, 0166, 0283 and 0284 did: each case gets a rule and the next (a hover, a scroll) still repaints the page.
- Vertices rewritten in place for a scroll: the upload stays proportional to the page, not to the change.

## Consequences

A frame costs what changed, and a scroll or a `transform` animation costs a uniform. In exchange, css and layout report what they changed to the chunk, the GPU holds a Document's chunks (bounded by what is painted plus a screen each way), batches no longer merge across a chunk's edge, and a change of paint order (a `z-index`) rebuilds the chunk round it.
