# 0310. An element is drawn as the gauge it is where its appearance is auto

- Status: Accepted
- Date: 2026-12-26
- Area: api
- Owner: user

## Context

An element given `ui.Range()` or `ui.ShowProgress()` does what a range input or a `progress` does and is drawn by nobody ([0300](0300-an-element-is-given-its-behaviour-a-tag-only-asks-for-one.md)). The kit's slider and progress bar leave HTML's tags ([ember#867](https://github.com/lantervale/ember/issues/867)) and must look as they did.

## Decision

- The engine draws such an element, and gives it a range's natural size, where its style says `appearance: auto` (`style.Appearance(style.AppearanceAuto)`). Nothing new is named.
- A check is drawn by the same rule: its tick, or a switch's thumb where it has the `switch` attribute.
- `appearance` is `none` unless a rule says otherwise, so an element that only has the behaviour is still drawn by nobody.
- An `input`, `button`, `select`, `textarea`, `progress` or `meter` keeps the look of its tag, whatever behaviour it is given.
- The parts (`::-webkit-slider-thumb`, `::-webkit-progress-value`…) stay `input`'s and `progress`'s: another element with no `appearance` is an element its rules draw.

## Alternatives

- The behaviour draws by itself: a program that shows its own bar, as `examples/94-behaviours` does, would have two.
- The kit builds its track, fill and thumb from elements: three more elements a slider, a second drawing of what paint draws already, and each program with a slider of its own would write it again.
- A new argument or property for the look: `appearance` says it already, in CSS and in Go.

## Consequences

A rule for `input` or `progress` no longer reaches the kit's two widgets, and one on their class does. An element that had the behaviour and `appearance: auto`, which did nothing until now, starts to show the engine's look.
