# 0306. A measure between two frames takes in nothing that arrived

- Status: Accepted
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

`Document.Layout` takes in the fonts, pictures and imported sheets that arrived since the last one. A program that reads sizes between two frames, as light does for a page's script, called it too. So one script could measure the same text twice and get two sizes, a font having landed between the two ([ember#1247](https://github.com/lantervale/ember/issues/1247)). In a browser a font is put to use between two tasks, never inside a script.

## Decision

- **`doc.Measure(size)` lays out as `Layout` does and takes nothing in.** What has arrived waits for the next `Layout`, the frame's. What the program changed is restyled, and the fonts and pictures the tree needs are asked for.
- **`Layout` is unchanged.** Every frame calls it.

## Alternatives

- **An option of `Layout`:** an option for one caller, and `Layout` would lose the type a program may pass it by.
- **`Hold` and `Release` round a script:** it also covers a frame drawn meanwhile, but it is a state. A script that throws, waits or is stopped must still release it, or the page never shows its fonts.

## Consequences

Two methods lay a Document out: a frame, or a test, wants `Layout`; a program that asks for sizes between frames wants `Measure`. Frames drawn while a script waits, for an `alert` say, take arrivals in, so sizes read before and after it may differ. A Document that is only ever measured never takes in a font or a picture.
