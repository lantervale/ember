# 0279. Chrome 159's computed values are followed where they follow the spec

- Status: Accepted
- Date: 2026-12-14
- Area: api
- Owner: engine

## Context

The ui Chrome tests run against Chrome 158 (`ui/internal/chrome/VERSION`). Chrome 159 computes four things otherwise (#654), and the pin will move to it.

## Decision

- **A percentage in a line-height's `sign()`** is of the font size, as everywhere else in the line-height. This is CSS Values 4, and what 159 does. 158 read it as of 100 pixels, and ui followed that.
- **border-spacing** is kept down to a 64th of a device pixel, the layout unit Chrome 159 stores it in (3.7px is 3.6875px on a display of one pixel a point). It is not snapped to whole device pixels as a border width is: CSS names no snapping for it, and 159 does none. 158 snapped it, and ui followed that.
- **Background and blend lists:** each longhand's computed value is its own list as declared, not repeated or cut to the number of pictures. This is CSS Values 4 (coordinating list properties) and what 159 does. ui's `ComputedValue` already wrote them so; ui's own Chrome tests wrote them at the pictures' length, as 158 does.
- The Chrome tests compare the first two from Chrome 159 on, and write the lists at 158's or 159's length by the Chrome they run against. Under the pinned 158 the first two are skipped.

## Alternatives

- Keep 158's readings until the pin moves: the pin bump would then carry engine changes it does not name.
- Record 159's border-spacing precision as Chrome's own and keep snapping: snapping is not in the spec, and a table's spacing would be up to a device pixel off Chrome's once the pin moves.

## Consequences

Until the pin moves, CI holds the sign() line-height and border-spacing only through ui's own tests, not against Chrome. A table's border-spacing can be a fraction of a device pixel, as Chrome 159's is.
