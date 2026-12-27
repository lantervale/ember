# 0319. A :has() restyles when its answer turns

- Status: Accepted (adds to [0290](0290-a-has-above-the-subject-restyles-its-subjects.md))
- Date: 2026-12-27
- Area: core
- Owner: engine

## Context

Decision 0290 flags an element when what changed around it can turn one of its `:has()`. On github.com none turns while the page loads, and each large frame still restyled some 1,340 elements for one: a script adds an element, `html` has a `:has()` that reads elements, and all its selectors' subjects are styled again to the same result (#1635).

## Decision

- An element keeps what each `:has()` asked of it answered when the styles that read it were worked out (`HasAnswers`, `internal/selectors/pass.go`).
- A change that can turn a `:has()` has it answered again before the restyle. The element is flagged when the answer is another, and left alone when it is the same.
- A `:has()` with no answer kept flags nothing: it was never asked, so no style depends on it. When another part of its selector comes to match, that part's own change restyles the subject, which asks it then.
- Only a restyle keeps answers, for its own tree. An inspection, or a script's query, reads the page between two restyles, and an answer it left would hide a turn. Restyles of two documents take turns.
- The answers to the `:has()` of a sheet that went are dropped with it.

## Alternatives

- Flagging where no answer is kept, to be safe: on github.com the widest selector is of that kind, asked of nothing as its subject is not on the page, so nothing would be gained.
- Keeping the answers in one map for the document: an element taken out and put back would have lost them, with the styles under it kept.

## Consequences

A change costs one answer for each `:has()` it can turn, where it cost a restyle of their subjects. The answers are now part of what makes a restyle right: a `:has()` asked for a style outside `restyler.run` would miss its turns. A random test compares pages changed step by step with pages styled afresh.
