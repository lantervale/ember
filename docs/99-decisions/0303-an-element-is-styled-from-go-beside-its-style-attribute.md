# 0303. An element is styled from Go, beside its style attribute

- Status: Accepted
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

Decision 0299 has a program write its interface without CSS. A sheet's rules can be Go, but one element's own style (a window that moves, a bar that fills) could only be the text of its `style` attribute, which nobody reads in a program without `ember/css`.

## Decision

- **Two functions of `ui`:** `ui.Styled(settings ...style.Setting)`, an argument where the element is made, and `ui.SetStyled(n, settings...)` while it shows. Each setting takes the place of the one the element had of its property; the others stay.
- **They and the attribute are one style, in one place of the cascade.** On a property both give, the one written last wins, `!important` apart. The attribute is one text: writing it again, as each `css.Style` does, writes all of it again.
- **The `style` attribute reads back its text alone**, for `Node.Style`, a script and a `[style]` selector. The computed value is the one that won.
- **`style.RevertLayer`, written last, gives a property back to the sheets.** Nothing else takes one setting off.
- **A value its property refuses is dropped, with a warning told once**, as in a rule written in Go. It has still taken the place of the typed one before it: after 40 pixels then -5, the attribute's text shows, or the sheets' value without one.

They are functions, not methods of a node: `internal/dom` cannot import the declarations.

## Alternatives

- **The typed value always wins over the text**, as first proposed: what a program shows would then depend on which form a line happens to use.
- **The typed value written into the attribute as text:** a program would need the language to be read again, which is what this avoids.
- **`SetStyled` replaces all the settings**, as `css.SetStyle` replaces the text: each caller would have to know what the others gave. The engine itself sets a window's place, size and depth apart.

## Consequences

A program that styles its elements so needs no CSS text for them; a custom property and a `calc()` wait for their own typed forms. Moving an element each frame costs a little more than by text the engine has read before: 79 allocations and 30,143 bytes a frame against 65 and 29,826, on a page of one element. An element without typed style pays nothing it did not pay before.
