# 0290. A :has() above the subject restyles its subjects

- Status: Accepted (supersedes [0113](0113-has-flags-its-anchors-before-the-cascade.md) for the subtree of an anchor)
- Date: 2026-12-15
- Area: api
- Owner: engine

## Context

Decision 0113 flags the anchors a change can turn and restyles a flagged anchor's whole subtree when a `:has()` stands above the subject of a selector (`.row:has(:hover) .label`). On GitHub's repository page a rule reads `:has()` on `<html>`, so each pointer frame that moved a hover under it restyled the document, some 1,360 elements: 79,000 of the 83,000 restyles of a pointer sweep (ember#754).

## Decision

- A `:has()` on a compound above the subject is indexed as a class read above the subject is (decision 0097's `subjects`): under a flagged anchor only the elements its selectors' subjects can be are restyled, `.label` and what inherits from it, not the subtree. An `:is()` or a `:where()` round the `:has()` keeps the outer selector's subject.
- A `:has()` before the subject (`.row:has(:hover) + .row`) still restyles the elements after the anchor, as 0113 says.
- An anchor is flagged only by a `:has()` that what changed can turn: one reading a state that moved, a class, id or attribute that changed, or any when children were added or removed; and a compound names an element only when its `:is()` and `:where()` alternatives can, so a bare `:has()` or an `:is(…):has(…)` on a page no longer flags every ancestor of every change.

## Alternatives

- Keeping the subtree restyle and caching `:has()` results: the walk stays, the cascade of 1,360 elements too.
- Chrome's invalidation sets: more precise for `:has()` with sibling combinators, far more code; the subjects index is already there for classes.

## Consequences

A flagged anchor costs its own restyle plus a walk of its subtree that restyles the subjects alone, as a class change above does. A rule whose subject names nothing (`:root:has(.x) *`) restyles the subtree as before.
