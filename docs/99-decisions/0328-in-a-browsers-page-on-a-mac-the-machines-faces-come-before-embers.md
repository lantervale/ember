# 0328. In a browser's page on a Mac, the machine's faces come before ember's

- Status: Accepted
- Date: 2027-01-02
- Area: rendering
- Owner: user

## Context

What no font of a text has was drawn in ember's own monospaced face, Go Mono, and the machine was asked for the rest alone ([0227](0227-what-no-face-has-falls-back-to-the-machines-faces-as-chrome-asks-the-platform.md)). So beside Times 337 signs of a page were not in the face Chrome shows them in: arrows, small figures, fractions, ticks, boxes ([ember#1877](https://github.com/lantervale/ember/issues/1877)).

## Decision

- In a browser's page on macOS, one of `ui.SystemFonts()`, `ui.BrowserSheets()` and `ui.ScrollingViewport()`, the machine's faces are asked first. Go Mono draws what none of them has.
- Every other Document keeps the order: Go Mono, then the machine.
- Measuring, painting, vertical lines and the page's own fetched fonts go by the same order.

## Alternatives

- The machine first in every Document with `ui.SystemFonts()`: a program's arrows and ticks would change with the machine it runs on.
- The same on Windows and Linux now: their order of faces for signs has not been compared with Chrome's sign by sign.
- Go Mono first everywhere, as it was: the same signs on every machine, and none of them Chrome's.

## Consequences

A page on a Mac shows its signs as Chrome does, and its lines are as high as there. The same page shows other signs on another system, as it does in a browser.
