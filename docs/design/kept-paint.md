# Kept paint: chunks the GPU holds

Status: **approved (decision 0286, ember#753); mostly built.** On main (ember v0.2.9): PRs 1 to 4 (#766, #773, #779, #788, #799, #802), PR 9 (#801), PR 10 (#797) and the open list's whole paint (#955). Open: PR 5 (#804, a draft) and the glyph residue's second half (#792, #953 in review). Not started: PRs 6, 7 and 8. Phase 2 of the rendering speed strategy (ember#748).

## The idea

A Document's drawing is a composition: the frame's own list, holding in paint order references to chunks the GPU already holds. A chunk is a range of drawing in its own space (a stacking context, what a scroller scrolls, a slab of a long flow), uploaded once when built. A reference carries a placement: a translation (then a 2D transform), an opacity and the clip the chunk shows through, applied by the GPU. A change rebuilds the chunks it lands in; a scroll or a `transform` or `opacity` animation moves a placement.

A whole paint stays the reference: `EMBER_UI_KEPT=check` flattens the composition and compares it with a whole paint, vertex for vertex; `=off` paints whole. Every test suite runs under `check` once, as the cull does under `EMBER_UI_CULL=check`.

## Where the time goes today

Measured on 15 December 2026, ember main 16d05ada, this machine (M4, 10 cores, loaded).

| Scenario | Cost | Measured by |
|---|---|---|
| Scroll of the long page | 2.6 ms a frame, 10,021 vertices sent again | `BenchmarkLongPageScrollFrame/culled` |
| Pointer moves over the long page | 4.7 ms a frame | `BenchmarkLongPagePointerFrame/culled` |
| A still page under a backdrop filter | 7.6 µs of paint, every pass re-rendered | `BenchmarkAStillPageUnderABackdropFilter` (ember#750) |
| github.com/Anbeeld/WRITING.md at rest | 785 ms of CPU a second | light#256 |

## The pull requests

Each is shippable alone, measured before and after in its hand-over, and gated by the Chrome pixel suite and the ui suites under `EMBER_UI_KEPT=check`.

| # | Pull request | What changes | Measure |
|---|---|---|---|
| 1 | Kept ranges on the GPU | `draw.Kept`: a range of a List kept with its own GPU buffer range, uploaded once; a List draws one by reference (`List.Draw(kept, placement)`), and the GPU draws it from where it holds it. A Recording becomes a kept range: a replayed frame uploads its references, not its vertices. `Flatten` and `EMBER_UI_KEPT` land with it. A GPU stat counts the bytes uploaded a frame. | Bytes uploaded on a replayed frame: all → 0. GPU goldens unchanged. |
| 2 | Placement: the scroll | A reference carries a translation, an opacity and a clip, in a uniform. What the viewport scrolls is one chunk in unscrolled space, built one screen ahead each way, its sticky and fixed boxes apart (they are Loose already); a scroll frame changes the placement. Scroll placements snap to device pixels. A page with a background fixed to the viewport builds no chunk, which a placement would move: its scroll frames repaint. A page in an iframe is a chunk too, from its first scroll on (ember#1915): it is drawn under none of the clips round the iframe, which would move with it, and cut to them after; under a clip that is no rectangle, in a picture, scaled or across the window's edge, it repaints. It is drawn ahead once eight scrolls in a row came with no other change, then sixteen and so on while the drawings ahead are thrown away: one costs about two, and an article whose pictures come as it scrolls never rests for long. | `BenchmarkLongPageScrollFrame` 2.6 ms → under 0.5 ms, vertices a frame → near 0. |
| 3a | A tree of chunks | A paint's drawing is a tree of chunks, each a gap of the chunk round it, the live parts its leaves drawn again in place, a stacking context a chunk when its shown values move or a part lies in its picture: the general form of the gaps of 0052, 0166 and 0283, which it replaces, nested; the live parts drawn apart on top go, every frame is kept round its gaps. Not every stacking context is a chunk: a chunk breaks the batches merged across contexts, so the policy names which (the live, the moving, then the sticky and fixed of 3b). | No behaviour change: the check exact, the suites under it. |
| 3b | Sticky and fixed boxes placed | A sticky or fixed box is a chunk kept by reference and placed by its own move, so a scroll of a page with a sticky header places two chunks and paints nothing. So is one in a box that cuts it, where that cuts the same of it after the scroll. | New `BenchmarkStickyPageScrollFrame` under 0.5 ms; the corpus scroll scenario reported. |
| 3c | A translation placed | A moving element whose `transform` is a translation is placed by it; its animation paints nothing. One that slides behind the edge of a box, or of the window, is drawn once under none of the clips round it, and cut to them after each move (ember#1976); under a clip that is no rectangle it is painted at each frame. | A translate animation frame paints nothing; captures byte-identical mid-translate. |
| 4 | A change rebuilds its chunk | css hands paint the elements it restyled (its dirty roots), layout the boxes whose place or size moved; paint rebuilds the chunks that own them, in place in the composition, and nothing else. | New `BenchmarkLongPageHoverFrame` (a hover changing one link): under 0.5 ms with PR 5. |
| 5 | Slabs of a long flow | A flow with no stacking context is cut into chunks by height, about a screen each, so a hover rebuilds one slab. | The hover benchmark under 0.5 ms; `BenchmarkLongPagePointerFrame`. |
| 6 | Pictures keep their texture | A pass's list is a composition; the GPU re-renders a pass only when a chunk in it or a placement changed, a backdrop also when what lies behind it did. Replaces 0284. | github.com at rest, with phase 1: 785 → under 100 ms of CPU a second. `BenchmarkAStillPageUnderABackdropFilter` passes 18 → 0 rendered. |
| 7 | A blurred text shadow as one picture | Drawn once into a kept texture in place of up to 49 copies of the text. | Vertices and time of a page with text shadows. |
| 8 | Instances | One instance per rectangle or glyph in place of four 68-byte vertices and six indices. | Bytes a chunk; `bench2d` wave23. |
| 9 | Gradients in the shader | A gradient as one instance the fragment shader shades, not triangles cut on the CPU. | Vertices of the kit pages. |
| 10 | Glyph rectangles | A new glyph uploaded as its rectangle of the atlas, not the whole atlas. | Bytes uploaded on a frame that shapes new text. |

PRs 1, 2 and 3b reach the scroll gate; 3a to 5 the hover gate; 6 the GitHub case; 7 to 10 the GPU data. 8 to 10 are independent of each other and of 3 to 7.

## Boundaries

- engine-core (phase 1, ember#752) owns the frame loop and the present: frames on demand, no present when no Document changed, a pointer move that repaints nothing. This work owns `internal/draw` (lists, recordings, kept ranges), the 2D upload and draw in `gpu`, `ui/paint` and the Document's replay. Phase 1's "a kept frame's vertices are not sent again" is PR 1 here.
- css-om (phase 0, ember#751) owns the corpus and the harness; the benchmarks above are the engine's own, run in each hand-over until the harness runs them.
- ui-engineer (phase 3, ember#754) owns the style; PR 4 takes the restyled elements from css as it reports them today (the dirty roots), and follows phase 3's finer signal when it lands.

## Risks

- Paint order and clips: a chunk's clips are in its own space and move with its placement; a chunk under a turned transform keeps the rounded clip's local path of decision 0058. `check` mode holds every suite to a whole paint.
- Text phase: a chunk translated by a fraction of a device pixel would shift its glyphs' phase; scroll placements snap, a `transform` animation shows the phase of the paint, as Chrome's composited layers do.
- Glyph grid: glyph positions are quantized in the window's grid, not the drawing list's (decision 0297, ember#792), so a frame placed by whole device pixels under a fractional zoom or a translated transform draws what a whole paint at that place does, a turned chunk's text is quantized from its own lines, and the kept-frame check holds placed frames there too, a shape's measures in pixels within the tolerance its positions get (ember#792).
- Memory: a Document's chunks are bounded by what is painted plus one screen each way; a chunk whose element leaves the tree, or is not painted, frees its range.
- The scroll gate counts layout's refresh on a scroll (sticky and fixed boxes); if that alone is near 0.5 ms, phase 4 takes it.
