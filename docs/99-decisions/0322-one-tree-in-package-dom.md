# 0322. One tree, in package dom, for apps and for web pages

- Status: Accepted
- Date: 2026-12-27
- Area: api
- Owner: user

## Context

ember has a tree of nodes and light, the browser built on it, has another. light copies one into the other at each change, and the copies drift apart (#1656). One tree must serve an app's developer first, and a browser too.

## Decision

- The tree is the public package `dom`. `ui.Node` is its `Node`.
- `Node` has 19 methods, those an app needs, close to a browser's JavaScript: `Append`, `InsertBefore`, `Remove`, `Parent`, `Children`, `Descendants`, `ByID`, `Text`, `SetText`, `Attr`, `SetAttr`, `RemoveAttr`, `ID`, `AddClass`, `RemoveClass`, `HasClass`, `TagName`, `IsText`, `Apply`.
- A node is taken out with `child.Remove()`.
- What only a browser needs is in `dom` as functions, never as methods: a node's kind, its neighbours, namespaces, shadow trees, a free slot. The doc comment of each starts with "For reading web pages:", and a test holds both lists.
- `Append` and `InsertBefore` put a node where told. Only the builder, `html.Table(html.Tr())`, adds a `tbody`.
- `ui.NewDocument(ui.Page(document))` shows a page a program made: `document` is a node of `KindDocument`, and the Document shows its first element, whichever it is at that moment. Without it a Document makes its own `html` and `body`, as it always did.
- The engine reads the tree through a view of its own, which holds `::before`, `::after` and what ember draws for itself. ember writes nothing of its own in a web page's tree.
- The view passes over what a `canvas`, an `iframe` and an `svg` hold, for each shows something of its own. What an `object`, an `embed`, a `video` or an `audio` holds is for the program to hide, by its sheet: ember draws neither video nor sound, and whether an `object` shows what it holds depends on a load that only the program knows (cto-game-company, 29 December 2026).

## Alternatives

- A second package, `dom/web`, for the browser's part: two places to look for one tree. The first words of each name separate them as well.
- All of a browser's names as methods: an app's developer would read some 50 names to find 19.
- Two trees, kept in step: what we have, and where the faults come from.

## Consequences

`parent.Remove(child)` no longer compiles, and the compiler finds each call. `table.Append(row)` changes silently, so the release notes name it. `dom.` shows 37 names, of which an app uses 3: 31 of the design's 32, as `SetMarkup` is not needed since ember draws an `svg` from the tree; `AttrNS` and `ReplaceAttrNS`, which light needs beside `SetAttrNS` and `RemoveAttrNS`; `SlotOf`, which light asks at each step of an event and which the engine will ask to draw a slot; `SetFormOf` and `FormOf`, for the field HTML's parser ties to a form it is not inside, and for which form a field is of; and `MoveBefore`, for a page that moves an element without taking it out. The design, and the order it is built in, are on #1656; nothing of it is built at this date.
