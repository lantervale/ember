# 0285. A computed style is shared groups, and only what rules set is applied

- Status: Accepted
- Date: 2026-12-15
- Area: api
- Owner: user

## Context

An element's computed style is one `style.Computed` of 10,064 bytes (Box 1,776, Flex 136, Grid 304, Text 1,240, Look 6,584), written whole for every element restyled: every one of the 328 longhands is applied, set by a rule or not, by inheriting or resetting it one by one. `BenchmarkRestyleArticle` (5,628 elements) costs 11.8 µs and 1.45 KB an element; half of it is writing and clearing those 10 KB (`blank`, `reset`, `memclr`), a quarter the loop over the longhands, and matching under a tenth (#754, strategy #748 phase 3). Layout compares whole styles too, so a change of colour makes it look again.

## Decision

- `style.Computed` becomes groups behind pointers: the inherited text and font, the box (what layout reads: Box, Flex, Grid), the look (what paint reads), and the rare rest. A group is never written in place once an element holds it: an element shares its parent's inherited group and the initial box, look and rare groups until a rule sets a longhand of one, which copies that group first (copy on write). So a `Computed` is held behind a pointer and never copied as a value, which would share its groups: `style.Blank`, `Initial` and `Clone` make one, `Assign` writes one over, and a test type-checks ui for a value of it or a group given from one style to another.
- Only the longhands the cascade sets are applied. The others come whole with their group: the inherited ones from the parent's, the rest from the initial values. The longhands whose application has a side effect (`font-size`'s keyword and monospace rule, `color-scheme`, `line-height`, `color`'s `ColorInherited`, the `currentColor` followers) keep it.
- Two styles are compared pointer first, group by group; layout compares the box group alone (#748, phase 4).
- A cache of computed styles, keyed by the cascaded declarations, the element's tag and its parent's style (the pointer: a parent whose style did not change keeps it, so a restyle below it hits), answers an element matched by the same rules under the same parent in one lookup, siblings and cousins first. A style attribute or presentational attributes, parsed once per text, count as declarations like a rule's. Elements with a `lang`, running animations or transitions, or values read off the element (`attr()`, `random()`, `sibling-index()`, container and viewport units, the top layer, a scrollbar rule) are never cached. What the element's `::selection` rules declare is part of the key, so a rule for every element's selection keeps none out (ember#1678). The text, flex and grid groups are allocated only when a style writes one (`OwnText`, `OwnFlex`, `OwnGrid`): the block holds the box and look groups, and a style started from its parent (`Bare`, `Start`) shares its parent's text and the initial flex and grid, with no slot going unused. The look longhands few rules set (the masks, the clip and shape paths, the border shape, the motion path, the border image, the object view box: 4.6 KB of the look's 6.6) sit behind a pointer, `Rare`, shared with the initial style until a rule writes one of them; every write goes through `OwnRare`. A `::before` or `::after` is cached the same way under its element's style, so the pseudo-elements of elements alike hold one style, and an element whose style a restyle leaves equal finds its pseudo-elements' again. The cache lives in `Transitions`, empties with its sheets, media and fonts, and lets go of the entries a restyle did not use once over its cap. On the saved Wikipedia article 64% of the elements are answered from it, against 69% that an exact key by values could; on the synthetic article 8.5%, its bound.
- Custom properties stay one map an element shares with its parent until it sets one.
- Each step lands in its own pull request, measured on `BenchmarkRestyleArticle` and a saved real page, and gated by every incremental restyle equalling a whole restyle (as #736 tests) and the css WPT areas unchanged. The target is 2 µs an element.

## Alternatives

- Keep one struct and apply only what rules set: saves the loop, not the 10 KB written an element, which is half the cost, and leaves layout comparing whole styles.
- A bit set of the longhands set, kept beside the struct, for the comparisons: cheaper comparisons, the same writes.
- Chrome's full design (every group shared, a matched-properties cache over the whole style, the style in parallel): where this goes, after phase 4's layout cache and phase 5's threads; the groups and the cache are its first two steps.

## Consequences

A restyle writes only the groups a rule changes, so a page of many elements and few rules costs a fraction. Code that wrote into a `Computed` it did not own (paint's `Shown`, the first-line and first-letter styles, `paintOnly`) copies the group first; a group written in place is a bug the tests look for. The cache trades memory for time, bounded by the number of distinct matched sets.
