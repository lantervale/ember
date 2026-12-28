# 0318. Selector buckets are keyed by name hashes

- Status: Accepted
- Date: 2026-12-27
- Area: core
- Owner: engine

## Context

The buckets of decision [0316](0316-selectors-are-filed-by-what-their-subject-asks.md) cut the selectors an element runs by eight, and the time barely moved: what was left of `matchedFor` on github.com was reaching the buckets, string-keyed maps looked up by each element's id, classes and attribute names (`mapaccess*_faststr` a fifth of the self time on the M4), not running the selectors (#1605).

## Decision

- The buckets are keyed by a 32-bit hash of the name (`dom.NameHash`, FNV-1a with the kind first, the one the ancestor filter used already); an element keeps the hashes of its id, its classes and its attributes' names beside them, made where they are set, and a sheet's index files its selectors by the same hashes.
- Two names may share a hash: the selector always compares the real names after the hash, so a shared hash costs a selector tried for nothing, never a match or a miss. A test builds two colliding names and runs them through the buckets.

## Alternatives

- An interning table, names to small integers: exact keys and slices in place of maps, but a table to own (per process, under a lock, or per Document, remade as sheets land) and the sheets' indexes no longer shared between documents.
- Leaving the strings: a map lookup per class per element per sheet, the cost measured.

## Consequences

Lookups are integer-keyed; the strings stay on the element and the compound for the comparison. A change of a name's hash function is a change of every index, built once per sheet, so it is a single function.
