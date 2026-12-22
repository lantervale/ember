# 0295. Every cache is listed, measured and emptied through one registry

- Status: Accepted
- Date: 2026-12-15
- Area: api
- Owner: user

## Context

The engine keeps more and more between frames (parsed sheets, measured text, shaped runs, glyph atlases, computed styles), each with its own limit and its own forgetting, and nothing told a program what they held, whether they paid, or let it drop them.

## Decision

- One pure package, `caches`: a `Cache` tells its `Stats` (name, owner, entries, bytes, limit and whether it bounds the bytes or the entries, hits, misses, drops since last emptied) and can `Empty` itself at any time, the next frame drawing the same pixels; a `Registry` lists caches and empties one name or all.
- A cache adds itself to a registry as it is made, so a later one appears without touching any list: `caches.Shared` for what every Document and window share (the parsed sheets, the engine faces' glyph atlases), `doc.Caches()` for a Document's own (its fonts' measured text and shaped runs, the atlases of the faces built for it, what its cascade keeps). A face twod builds on the program's (`NewFace`, `LoadFace`, an engine face `With` fallbacks) lists its atlases with the shared ones; one an engine package wraps for a Document is listed by that Document alone, as one cache with its fallbacks, so a closed window's faces go with it.
- Counters are plain fields on the cache's own path: nothing locked, nothing allocated on a read.
- Emptying a glyph atlas drops the face's fonts, not their atlases: whoever still holds a font draws on with it, and new text makes the font anew.

## Alternatives

- A method on the Document alone: the atlases of the engine's faces and the parsed sheets are not a Document's, and a program with several Documents would sum them by hand anyway.
- Resetting an atlas in place, to free its memory at once: a frame's draw list may still name its glyphs, and would draw the wrong ones until the next paint.

## Consequences

A tuning screen can show every cache of the engine and empty it, and a cache added later costs its author a `Stats` and an `Empty`; the glyph memory of a font emptied goes only once nothing draws with it.
