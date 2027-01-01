# 0282. A ruby is a line of columns, each an annotation on its base

- Status: Accepted
- Date: 2026-12-14
- Area: rendering
- Owner: engine

## Context

Merlin's ruling on #383: ruby tags with ruby layout, annotations over their bases, the ruby as wide as the wider of the two and the line taller by them, no half version. ui laid nothing out as ruby.

## Decision

- `display: ruby` and `ruby-text` are read, as in Chrome; `ruby-base` and the containers are not. `ruby`, `rt` and `rtc` take Chrome's default style; an `rb` is the content it holds; an `rp` is hidden.
- Amended 28 December 2026 (ember#1766): Chrome 158's own sheet makes an annotation of an `rt` that is the child of a `ruby`, and of nothing else. An `rtc`, and an `rt` in one or outside a ruby, are inline text of the size round them. `rtc` had been taken for an annotation.
- A ruby is an inline box. Its children pair as Chrome's do: each annotation with the base content written since the one before. A pair is an anonymous inline-block column, its annotation's block over a block of its base, each placed by `ruby-align`; a base without an annotation stands on the line as any inline content.
- Amended 28 December 2026 (ember#1844): `ruby-align` places a base and an annotation in their column. Both had been centred. A right-to-left base keeps the same room at both ends, where Chrome leaves it all on one side.
- The annotation's em box stands on its base's em box, by the fonts' typographic ascent (`ruby-position: under` below it). The column reaches up to the annotation's em box, so the line grows by what the annotation stands above it, its line gap left to overflow, as Chrome measures it.
- Amended 28 December 2026 (ember#1766): the base's em box is that of each of its texts, in its own font and place, with the border box of each box in its line; over a base in which nothing has a size, or none, the annotation stands on the line the ruby is in, as tall as its block makes it. It had been the ruby's own font's, whatever the base held.
- Amended 31 December 2026 (ember#1766): in vertical text whose letters may stand upright, an em box reaches half an em to either side of the line's middle, not by the typographic ascent. Over a base is its right side in `vertical-lr` too, where it had been the left.
- Amended 31 December 2026 (ember#1766): an annotation with a margin, a border or a padding across its line stands by its whole line and those edges, not by its em box, even where they add up to nothing; what it reaches never ends on the other side of its baseline.
- A line breaks before a ruby with its first column, or between its columns, never between its edge and a column.

## Alternatives

- Laying the base out on the line itself and hanging the annotation over it: closer to Chrome's boxes (an `rb` stretched across its column, overhang, `::first-line`), but it needs the line breaker and the line box to know ruby, where columns reuse inline-blocks whole.
- Light building the tags as spans: the annotation sits in the line, and an `rt {}` rule matches nothing (#383).

## Consequences

Rubies of text and their line heights match Chrome's to the layout unit. What a column being a block of its own leaves out is in 10-missing.md: overhang, a first line's annotation reaching into the margin above, `::first-line`, tabs and justification across a ruby, and `display: block ruby`.
