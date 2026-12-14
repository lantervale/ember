# 0281. A Document names the faces of the generic families

- Status: Accepted
- Date: 2026-12-14
- Area: api
- Owner: user

## Context

ember draws `serif`, `sans-serif` and the initial `font-family` in Go, and `monospace` in Go Mono. Chrome draws them in its standard fonts: Times, Helvetica and Courier on macOS, with Times as the initial value. A page that names a generic family, or resets its root with `font: inherit`, drew in Go while Chrome drew Times. light could only set Times on `html` through a sheet rule (#610, leftover 1).

## Decision

- `ui.GenericFamilies(ui.Families{Serif, SansSerif, Monospace, Initial})`, a Document option: each generic family draws with the first family of its list the Document has, else the engine's face. Go stays the default.
- `Initial` becomes `font-family`'s initial value: the root inherits it, `initial` gives it back, `getComputedStyle` writes it, and a list of families the Document lacks draws with it.
- Ruled by Merlin on 14 December.

## Alternatives

- A page sheet that sets `html { font-family: Times }`, as light did: `font: inherit` on the root and `font-family: initial` still gave sans-serif, and so Go.
- Making Times, Helvetica and Courier ember's defaults: a game's screens would change with the machine's fonts, and ember ships none of them.

## Consequences

A browser on ember draws the generic families as Chrome does. A game Document is unchanged. The computed initial `font-family` is the face named, so a Document with the option no longer reads `sans-serif` there.
