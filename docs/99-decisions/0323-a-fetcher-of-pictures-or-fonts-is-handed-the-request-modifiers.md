# 0323. A fetcher of pictures or fonts is handed the request modifiers

- Status: Accepted, the names for Merlin to confirm
- Date: 2026-12-28
- Area: api
- Owner: architect

## Context

CSS lets a `url()` say how its file is requested: `cross-origin()`, `referrer-policy()` and `integrity()`. ember read them and handed its fetchers the address alone, so a browser built on ember drew pictures Chrome blocks, and used a font whose `integrity()` did not match ([ember#1632](https://github.com/lantervale/ember/issues/1632)).

## Decision

- **`type ImageFetcher func(url string, modifiers RequestModifiers) ([]byte, error)`,** and **`type FontFetcher func(url, sheet string, modifiers RequestModifiers) (held []byte, fetch func() ([]byte, error))`.** `RequestModifiers` has a `CrossOrigin`, a `ReferrerPolicy` and an `Integrity`. All zero is a `url()` that says nothing, and an `img`.
- **`CrossOrigin` and `ReferrerPolicy` are types with a constant for each keyword,** whose text is the one the Fetch and Referrer Policy standards use. `Integrity` is the text of an `integrity` attribute.
- **ember checks none of them.** Only the fetcher knows the page's origin and the answer's headers.
- **One address with two sets of modifiers is two pictures, or two fonts,** each asked for once, as one may be blocked and the other not.

## Alternatives

- **A second option beside the fetcher:** no program changes, but two functions answer for one address, as decision [0308](0308-a-font-fetcher-hands-over-what-it-holds-or-its-fetch.md) refused for fonts.
- **A request struct in place of both arguments:** room to grow, but every fetcher then reads its address from a field.
- **The modifiers as CSS text:** each fetcher would parse it.

## Consequences

Every fetcher of pictures or fonts takes one more argument, and does not compile until it does. A game's passes over it. The fetcher of imported sheets has the same gap and keeps its shape for now.
