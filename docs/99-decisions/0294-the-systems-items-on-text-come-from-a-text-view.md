# 0294. The system's items on text come from a text view

- Status: Accepted
- Date: 2026-12-22
- Area: api
- Owner: engine

## Context

macOS adds items of its own to a context menu over selected text: Look Up, Translate, Share, the user's Services. `win.PopUpMenu` ([0292](0292-a-window-pops-up-the-systems-own-menu-between-frames.md)) showed only the program's. AppKit makes the first two for its own text views alone, with no public call for them, and what they open stands beside the view that holds the text.

## Decision

- The program asks: `platform.SelectedText(text)`, an option of `PopUpMenu`. Without it, or over spaces alone, the menu holds the program's items and nothing else.
- On macOS the text is held by an `NSTextView` that shows nothing and takes no event, its first letter where the menu opens. Its own context menu gives the first group, Look Up and Translate, moved into ours as they are; Share is `NSSharingServicePicker`'s item; the menu opens for that view, so AppKit adds Services.
- The first group is told by where it stands, before the first separator and ahead of Cut and Copy, never by a private name: should AppKit change it, items go missing and nothing breaks.
- The system carries out its items. One chosen closes the menu with no item, as a dismissal does.

## Alternatives

- **Building the items ourselves:** Look Up has a public call and no title in the user's language, and Translate has neither.
- **Always adding them:** a menu over a link or a picture has no text to look up, and only the program knows.
- **The text view's whole menu:** its Cut, Copy, Font and Spelling act on that view, not on the program's text.

## Consequences

The view stays in the window until the next such menu, as what its items open stands beside it. It is no part of the window for VoiceOver. AppKit lays out what it holds before the menu opens, so it holds the first 50,000 characters of a longer text, for Look Up and Translate; Share and Services have it all. Services show as the user has them switched on. Windows and Linux add nothing.
