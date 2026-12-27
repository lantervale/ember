# 0320. A name read above restyles where the others are

- Status: Accepted (adds to [0319](0319-a-has-restyles-when-its-answer-turns.md))
- Date: 2026-12-27
- Area: core
- Owner: engine

## Context

`.menu .open .item` reads `open` above its subject. When an element gains or loses that class, every `.item` below it was styled again, in a `.menu` or not. On github.com a class set high in the page restyled hundreds of elements whose selectors needed other names that are nowhere above them (#1635).

## Decision

- Each kind of subject keeps, with its name, the lists of names its selectors need above it, one list a selector (`needed`, `internal/cascade/subjects.go`).
- When a name read above changes, an element below is restyled if it can be a subject and one of its lists may be whole among its ancestors. The filter of ancestors that spares the matching answers it.
- The names an ancestor just lost are put in that filter too: a style that depended on them must be worked out again.
- Past 32 lists a subject counts as needing nothing, and is restyled as before.

## Alternatives

- Matching the selector whole for each element below: exact, and as dear as the restyle it would spare.
- One list for each subject, of the names all its selectors share: on a large sheet the selectors of a common class share none.

## Consequences

The filter can say yes for names that are not there, never no for names that are, so an element is at worst restyled for nothing. What changed must reach the filter before the walk goes below it: a name lost and left out would keep an old style. A random test compares pages changed step by step with pages styled afresh.
