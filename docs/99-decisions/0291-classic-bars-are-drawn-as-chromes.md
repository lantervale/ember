# 0291. Classic bars are drawn as Chrome's

- Status: Accepted
- Date: 2026-12-16
- Area: api
- Owner: engine

## Context

A box that scrolls keeps a 15-point gutter for its bar (decision 0083), but with no `scrollbar-color` ui drew there only a white thumb at a quarter, made for kit's dark screens: on a light page the bar was invisible (ember#812, found in light's developer tools). Chrome draws a classic bar in such a gutter in the look of the box's color scheme.

## Decision

- A classic bar with `scrollbar-color: auto` and no `::-webkit-scrollbar` rules is drawn as Chrome 159 draws macOS's classic bars, measured with overlay bars off: a track of #fafafa with a line along its side by the content (#e8e8e8) and one along its outer side (#ededed, through the corner), a round thumb 8 points thick, 4 in from the content's side and 3 from its ends, #c1c1c1, #7d7d7d under the pointer or pressed. In a dark color scheme: #2c2c2c, #3d3d3d, #515151, #6b6b6b and #939393.
- The thumb is sized and placed on the whole bar as a styled one is, no shorter than 18 points.
- kit's scrolling boxes declare `color-scheme: dark`, so its dark screens get the dark bars; its root keeps the light scheme, whose dark canvas would cover the game.
- The page export writes the same look as `::-webkit-scrollbar` parts, which every Chrome draws alike; `chrome.WithinClassicBars` holds a page to Chrome's own classic bars instead, on macOS.

## Alternatives

- Keep ui's faint thumb and fix only the light pages: no CSS tells a light page from a dark one but `color-scheme`, which is this decision.
- Draw Chrome's look only under `ui.BrowserSheets()`: light's own screens, where the bars were missing, are not pages.
- Reproduce kit's old thumb with `::-webkit-scrollbar` rules in kit: close to the old look, never exact, and kit's look would differ from Chrome's for the same CSS.

## Consequences

Every Document's classic bars change look: kit's turn into an opaque dark track with a gray thumb, plain pages' into Chrome's light ones. Overlay bars (`ui.OverlayScrollbars()`), `scrollbar-color` and styled parts are unchanged. Chrome on Linux and Windows draws its classic bars in a look of its own, so the comparison with Chrome's own bars runs on macOS.
