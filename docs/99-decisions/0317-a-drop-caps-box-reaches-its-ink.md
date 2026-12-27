# 0317. A drop cap's box reaches its ink

- Status: Accepted
- Date: 2026-12-27
- Area: rendering
- Owner: engine

## Context

Decision [0165](0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md) floats an `initial-letter` as tall as its capitals. That is where Chrome ends the lines beside a capital of a real font. WPT's `css/css-inline/initial-letter` pages are in Ahem, whose glyph fills its square down to the descent, and there Chrome's box ends at the descent: 80 px for `initial-letter: 3` at 20 px on 24 px lines, where the capitals are 64 (#1558).

## Decision

- The float runs from the cap height of the first line down to the letter's baseline, or to the bottom of its glyphs' ink where that is lower.
- In `vertical-rl` and `vertical-lr`, where Latin text is turned on its side, the ink is centred on the capitals' height and the float ends where it does. A p ends about where a D does, and an x sooner. Chrome 158 was measured on twelve letters at three sizes, and this gives its 36 answers within a pixel ([the table](https://github.com/lantervale/ember/pull/1640#issuecomment-8122361461)).
- Its baseline stays on the sink line's.
- A letter standing upright in a vertical line keeps the capitals' box.

## Alternatives

- The capitals and the font's descent for every letter: it passes the WPT pages and was tried (#1606), but a capital of a real font then keeps a line too many beside it, and `ui`'s Chrome tests fail (#1612 took it back).
- The capitals alone: the WPT pages fail.

## Consequences

The box depends on the letter as well as on the font: a Q or a p with a tail can shorten one more line than a D, and the same p none in a vertical paragraph.
