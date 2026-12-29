# 0324. A control the page frames drops its own frame

- Status: Accepted, the look for Merlin to confirm
- Date: 2026-12-28
- Area: api
- Owner: user

## Context

A field, a select and a button have a frame of their own while their appearance is not `none` ([0160](0160-a-control-of-appearance-none-is-drawn-from-its-css-and-its-parts.md)): a thin border, round corners, and a button's greys under the pointer. Chrome drops it as soon as the page sets a border or a background, and draws the control from its sheet: square corners, a 2-point inset border on an input, a 2-point outset one on a button. ember kept its corners and its thin border, so most pages that style a field showed it otherwise than Chrome.

## Decision

- **One rule for every Document, Chrome's.** The frame goes when the program or the page sets one of these, measured in Chrome 158: any border's color, style, width, radius or image, or any property of a background but `background-repeat` and `background-blend-mode`. On a field and a select, a shadow does it too.
- **What counts is where the winning value comes from**: a sheet of the program or of the page, `ui.Styled`, the `style` attribute. A value rolled back by `revert` does not count, nor one a running animation gives.
- **`ui.Defaults` and `ui.BaseStyle` do not count**, the kit's look among them: they are ember's side of the cascade, where Chrome's own sheet stands. A base style sets the corners it wants itself.
- **A checkbox, a radio, a range and a file keep their look**, and a select its arrow, as in Chrome.
- The rules of the frame carry a user agent's pseudo-class of their own, `:-ember-plain`, beside `:-ember-native`. The cascade matches again without them once it finds such a value, so the frame comes back with the rule, the class or the state that took it. An exported page marks these controls `data-ember-reframed`.

## Alternatives

- **For pages read as a browser's alone** (`ui.BrowserSheets`): a program would keep the corners it did not ask for, and a sheet would mean two things.
- **Take the frame out of the default sheet and paint it**, as Chrome does: every look ui draws in CSS would move into Go, as 0160 says.

## Consequences

A program that sets only a background on a bare `html.Input` or `html.Button` gets Chrome's 2-point border and no round corners. It says `border` and `border-radius` for the ones it wants.

A progress and a meter lose their look in Chrome in the same way. ember's keep it: it is painted in Go, not a rule of the sheet.
