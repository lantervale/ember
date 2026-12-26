# 0308. A font fetcher hands over what it holds, or its fetch

- Status: Accepted
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

A browser keeps a font from page to page, and lays the next page out with it at once. `ui.FontFetcher` ran off the frame, so a font the program already had still landed one layout late: the first frame, and a script measuring as the page is read, saw the fallback font ([ember#1305](https://github.com/lantervale/ember/issues/1305)).

## Decision

- **`type FontFetcher func(url, sheet string) (held []byte, fetch func() ([]byte, error))`.** ember calls it on the frame, once for each entry of a face's `src`, when text first needs the face.
- **Bytes held are used by the layout that asked,** a `Measure` too. `fetch` is then not called.
- **Without them, `fetch` runs off the frame,** once, and may take as long as it needs. The font lands at the next `Layout`, as before.
- **The order of `src` holds.** A held entry waits for the fetch of the one before it. Bytes that are no font are a warning, and so is an answer of neither bytes nor a fetch; the next entry is tried.
- **A fetcher must not wait before it answers.** ember cannot check it: one that does holds the frame.

## Alternatives

- **A second option, `HeldFonts`,** beside a fetcher left as it was: no program changes, but two functions answer for one address.
- **An interface with `Held` and `Fetch`:** a type to write where a function does.
- **A second result that is a plain value:** on the frame a fetch would hold it, off the frame the answer comes too late for the layout.

## Consequences

Every font fetcher is rewritten once, and does not compile until it is, so none that waits is called on the frame unnoticed. A held font is unpacked and parsed on the frame: 1 ms for a WOFF2 of 23 KB, 6 ms for one of 147 KB, on a busy M1 Max. ember keeps nothing of it from one Document to the next. The first layout with a held font runs twice. Fetchers of pictures and of sheets keep their shape.
