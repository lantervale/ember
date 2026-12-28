# 0309. A script's value past its property's range is kept where Chrome keeps it

- Status: Accepted
- Date: 2026-12-26
- Area: api
- Owner: engine

## Context

A script sets a corner radius below zero through the typed OM, `attributeStyleMap.set('border-end-end-radius', CSS.percent(-3.14))`. Chrome keeps `-3.14%` as the computed value and draws the corner square; a text's `calc(-3.14%)` it holds to `0%`. light hands ember the attribute's text, `calc(-3.14%)`, and since #1303 ember held it to `0%` as Chrome holds the text (ember#1344). CSS text has no way to say a value past a property's range but `calc()`.

## Decision

- **`css.Scripted()` reads a style attribute's declarations as a script's typed OM sets them.** light parses `name: calc(-3.14%)` with it and gives the declaration to `ui.SetStyled`, beside the attribute's text (decision 0303), after each write of the attribute.
- **A corner radius so set is kept below zero**, its computed value as set, `-3.14%` or `-30px`, and its drawing at 0: the length is `Floored`, held where it is used. A transition from it starts there, so the corner stays square until the movement passes 0, as Chrome's does.
- **Every other property holds the value to 0, as it holds a calculation.** Chrome 158 computes `0%` or `0px` for each of them (width, padding, gaps, flex-basis, min and max sizes, the border and outline widths), the corner radii alone keeping theirs.
- **The attribute's text stays `calc(-3.14%)`**, read back by `Node.Style`, a script's `el.style` and `attributeStyleMap.get`, which the typed OM tests want as a `CSSMathSum`.
- The corner radii are written from their style still or moving, as the other lengths held to a range are.

## Alternatives

- **Accept the difference and write it down**, as the release did: a page that sets a negative radius by typed OM and then moves that corner was round too early, and four typed OM checks stayed lost.
- **light writes the plain `-3.14%`** in the attribute, as Chrome's attribute reads: ember's parser would have to take an invalid text, and every page that writes one would be wrong with it.
- **A mark for every property**, kept wherever set: Chrome keeps only the radii, and the rest would read back values Chrome's computed style never gives.

## Consequences

A value a script sets past its property's range reads back as Chrome's does, for the radii; the engine's knowledge of where Chrome keeps one is in `resolveRadius` alone. light owes the call: the typed OM's write and a re-apply after each write of the attribute.
