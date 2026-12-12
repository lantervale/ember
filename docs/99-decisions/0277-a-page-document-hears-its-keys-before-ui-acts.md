# 0277. A page Document hears its keys before ui acts

- Status: Accepted
- Date: 2026-12-12
- Area: api
- Owner: engine

## Context

With an element focused, ui takes the navigation keys (Tab, the arrows, Enter, Space, Escape) and acts on them. Only the keys it leaves reach `OnKey`. A browser fires keydown first and lets the page prevent its action, so light's pages heard no keydown for those keys (#559).

## Decision

- `ui.KeysFirst()`, a Document option: `OnKey` hears every key pressed or repeated before ui acts. It goes to the focused element, else the open modal dialog, else the body, and bubbles as a keydown, as text fields already do ([0142](0142-the-pointer-and-the-keys-reach-callbacks-as-a-pages-dom-events.md)).
- `e.PreventDefault()` keeps ui from acting on that key: the focus move, the activation, Back or a modal's close.
- Those keys emit no `KeyPressed`.

## Alternatives

- Hear every key first in every Document: a game's `OnKey` on a screen's root would start hearing Tab and Enter, which today only move the focus and press.
- Let the program read the window's keys: ui captures the navigation keys, and the program could not keep ui from acting on them.

## Consequences

A browser-like Document gets its keys as a page does. Its `OnKey` handlers run before every focus move and activation, so they must stay cheap.
