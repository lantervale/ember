# 0288. A stylesheet is parsed once, where its text arrives

- Status: Accepted
- Date: 2026-12-15
- Area: api
- Owner: architect

## Context

A page's stylesheets were parsed one after the other, on the goroutine that built the page once every fetch was in (light's GitHub page: 22 sheets, 2.6 MB, 284 ms), and again on every page that brought the same sheets, which a site's pages all do. Phase 3 of the rendering speed strategy (#748) asks for a style that costs a fifth; parsing is the part of it that happens before any element is styled.

## Decision

- `ui.PrepareSheet(text, opts…)` parses a stylesheet on the caller's goroutine, where its text arrives: a fetch's goroutine for a linked sheet, the page's parser for a style element. `doc.AddPrepared`, `doc.InsertPrepared` and the `ui.CSSPrepared` option take it at the frame as `AddSheet`, `InsertSheet` and `ui.CSS` take a text, parsing nothing there. `ui.AsBrowser()` reads it as a Document under `ui.BrowserSheets()` does; a Document whose setting differs reads the text again, so what a page shows never depends on who prepared its sheets.
- Parsed sheets are kept by their text, the address their `url()` resolve from and the browser setting, shared by every Document of the process: `ui.DefaultKeptSheets` (64 MB of memory, about what the sheets of a few large sites take; it was 16 MB of text, some 400 MB of memory, until #1725) at most until the program says otherwise with `ui.KeepParsedSheets(bytes)` (a memory-against-speed value, so the program's setting, 0 keeping none), the least recently read leaving first, a sheet larger than the whole kept not. `Replace` and `PrepareSheet` read through it. A parsed `css.Sheet` is read-only once parsed, its index built once, so Documents share one; what a Document makes of it (its imports spliced, its media joined, its font faces) is its own.

## Alternatives

- Parsing in a goroutine inside `Replace` and joining at the frame: the frame would wait on the parse it just started, saving a frame's worth at most; where the text arrives is where the time is.
- A cache per Document: nothing shared between the pages of a site, which bring the same sheets, nor between a page and itself loaded again.
- An unbounded cache, or one keyed by a hash of the text: the first grows with everything browsed; the second costs a pass over the text that the map's own hashing already makes, and the key string shares the text's memory with the sheet that holds it.

## Consequences

A page parses each sheet where it arrives, beside the other fetches, and a page of a site seen before parses none of the site's sheets; a sheet whose text differs by a byte is parsed anew, and up to 64 MB of read stylesheets stays in memory while the program runs.
