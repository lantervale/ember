# 0317. A drop cap's box reaches its descent

- Status: Accepted
- Date: 2026-12-27
- Area: rendering
- Owner: engine

## Context

Decision [0165](0165-a-filter-element-runs-on-the-gpu-over-an-elements-picture-and-a-drop-cap-is-a-trimmed-float.md) floats an `initial-letter` as tall as its capitals, the content box css-inline trims it to. Chrome floats the capitals and the descent under them: every reference of WPT's `css/css-inline/initial-letter` stands in for the letter with a box of that height (80 px for `initial-letter: 3` in Ahem at 20 px on 24 px lines, where the capitals are 64), and where a first line is taller than the others (a ruby under its base) a fourth line flows beside the letter, which ember flowed under it (#1558).

## Decision

- The letter's float is as tall as its capitals and its descent, from the cap height of the first line down; its baseline stays on the sink line's.
- The lines beside it are the lines any float shortens: those its box reaches.

## Alternatives

- The capitals alone, as the text of css-inline reads: 23 pages of the folder fail against their references, which draw Chrome's box.
- Exactly `size` lines beside the letter: a rule of its own in the line layout, and not what Chrome draws when the lines differ in height.

## Consequences

The box is the glyph's, so a descender's room under the baseline is part of the float. 24 of the folder's 72 pages pass; the ones left are the vertical and sideways modes, margins and the raised letters.
