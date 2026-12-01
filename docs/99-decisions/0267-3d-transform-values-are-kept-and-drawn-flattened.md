# 0267. 3D transform values are kept and drawn flattened

- Status: Accepted
- Date: 2026-12-01
- Area: rendering
- Owner: engine

## Context

ui refused every 3D value of `translate`, `rotate` and `scale` (decision [0214](0214-translate-rotate-and-scale-are-their-own-values-before-transform.md)) and `transform`'s 3D functions, since it draws in 2D. A page written for browsers then lost the whole declaration, and the web-platform-tests of css-transforms failed on those values before checking anything else.

## Decision

- `translate`'s z, `scale`'s z and `rotate`'s axis are kept: they compute, cascade, interpolate and are written back as Chrome's `getComputedStyle` writes them.
- A turn about another axis than z interpolates about a shared axis, and by the shortest way between two (quaternions, as Chrome does).
- `transform`'s 3D functions (`translateZ()`, `translate3d()`, `scaleZ()`, `scale3d()`, `rotateX()`, `rotateY()`, `rotateZ()`, `rotate3d()`, `perspective()`, `matrix3d()`) are kept the same way: interpolated function by function, lists that differ as decomposed 3D matrices, and written as `matrix3d()` when the result leaves the page.
- They are drawn flattened: the box as seen along z without perspective, so a turn about x squeezes it vertically, a z moves nothing, a scale's z changes nothing and `perspective()` draws as nothing. ui draws no depth and no perspective.
- This replaces the third bullet of decision 0214; the rest of it stands.

## Alternatives

- Refusing them, as before: a 2D page loses nothing, but a page that tilts a box in 3D loses the whole transform, the 2D part included.
- Drawing them in 3D with perspective: closer to a browser, but a 3D pass ui's 2D paint does not have.

## Consequences

A 3D page shows its boxes flattened where a browser shows them in depth, and reads their values as a browser does.
