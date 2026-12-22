# 0289. Layout runs only where something changed

- Status: Accepted
- Date: 2026-12-15
- Area: rendering
- Owner: engine

## Context

A retained layout keeps the nodes whose subtree did not change and lays out the path to what did (`layout.Retained`), but measured on the pages of the bench (#774) most of a frame's layout went elsewhere: in a formatting context that has placed a float, every block skipped the layout cache, so a 15-node change in a Wikipedia article laid out 194 blocks and 4,000 boxes again, 45–50 ms, several times a scroll; the write pass rebuilt the boxes of every node that ran, whether its result changed or not; and the passes over the whole tree cost a 10-box change most of its time.

## Decision

- Among floats a block's cache entry holds the floats it could read from where it stood (`floatsSeen`: the context's width, the block's insets, the floats adjoining, how far each side clears to and the segments reaching below its top, measured from it): the entry is read among the same floats alone, and a block whose layout placed a float keeps no entry.
- The steps that follow, in order, each measured with the bench: a node whose result is the same keeps its boxes; the passes over the tree (live boxes, rounding, escapes, the write) visit the boxes that changed; words are shaped once and kept; a font landing lays out the text that uses it.
- Late layout of what stands off screen stays off unless a page asks for it (`content-visibility`): that is a setting of the program, not the engine's.

## Alternatives

- Keep the bypass: correct, and the cost above.
- Replay the floats a kept block placed: right too, and a later step; a block that places floats lays out again until then.
- Chrome's exclusion space, carried as an input of every block: more precise and a larger change than what the pages show is needed.

## Consequences

A block among floats is laid out again when a float it sees moves or grows, and kept otherwise; a block that places floats is laid out every time, as before.
