# 0316. Selectors are filed by what their subject asks

- Status: Accepted
- Date: 2026-12-27
- Area: core
- Owner: engine

## Context

The cascade files a sheet's selectors by their rightmost compound's id, else a class, else its type, and every other selector in one list every element tries. On github.com that list held 209 of the 229 selectors an element looked at, for 2.9 that matched: half of it attribute selectors (`[data-color-mode=…]`), a fifth `:is()` and `:where()` lists, a fifth `:root` rules for the theme's tokens, a tenth universal. Matching held half of the style span of a resize.

## Decision

- A selector whose subject has no id, class or type is filed by what else its subject asks, as Blink files them: under `:root` for the root element alone; under the name of its first attribute selector, tried by the elements holding that attribute (`class`, `id` and `style` as attributes stay with every element's); an `:is()` or `:where()` at the subject under each of its alternatives, once per alternative, a rule matched once an element whatever the alternatives that reach it.
- What asks nothing of its subject, or a `:not()`, a `[class…]`, stays in the list every element tries.
- A test holds the buckets to the flat list on random sheets and trees: both give every element the same style.

## Alternatives

- Leave the list as it is and make `Selector.Matches` cheaper: it was already turned down by the ancestors' filter before it ran, and 97 % of what ran matched nothing; no faster matching recovers a wasted try.
- A Bloom filter of the subject's names over the whole list, as the ancestors' filter: it still walks the list for every element, and the names are the buckets' keys already.

## Consequences

An element tries the selectors that can match it and a few universal ones; the entries move between buckets, a few tens of kilobytes more for the split lists over a page's sheets, nothing per element or per frame. A new pseudo-class that only some elements match earns a bucket the same way.
