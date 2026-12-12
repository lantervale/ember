# 0278. An element of a tag ui has none for carries its name

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: user

## Context

ui knows a fixed set of tags. light built every other element of a page, an unknown one (`<final>`) or a custom element (`<x-card>`), as a `div`: a type selector of its name never matched it, and it was a block, where HTML makes both inline. A selector naming such an element matched nothing in ui, and a game's sheet naming one got a warning, "ui has no <x> element; rule dropped".

## Decision

- `ui.Element(name, args…)` is an element of a tag ui has none for: the tag `dom.Unknown`, carrying its name in lower case (`Node.TagName()` gives every element's name). It is inline by default and has no look of its own, as HTML's unknown and custom elements.
- A type selector of a name ui has no tag for matches such elements by name, whatever the case, as Chrome matches `final` or `x-card`; it weighs as an element and is written back as its name.
- The warning for a selector naming an element ui has none of is gone, in a page's sheet and in a game's own: such a selector is valid CSS that matches the elements of that name, none when there are none, as in Chrome. A typo in a game's sheet (`buton`) is no longer told.

## Alternatives

- Keep the warning for a name no element of the Document carries: it needs the tree, so it would come a frame late and from the Document, not the parser, and a page adding `<final>` by script would warn first and match after. Merlin chose Chrome's silence.
- Map unknown tags onto `span` instead of `div`: inline, but still never matched by their name.

## Consequences

light builds an unknown or custom element with `ui.Element`, so pages style them by name and lay them out inline. A game may name its own elements too. A misspelt element name in a sheet matches nothing without a word; `doc.Warnings()` no longer catches it.
