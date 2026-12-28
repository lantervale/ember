# Selectors in Go

A selector names the elements a rule is for: `.item`, `#menu > .item:hover`, `input::placeholder`. In ui it is a value you build from Go, with no text to write or read: `ui/selector` holds it, and the engine matches elements against it alone. The stylesheet language reads its text into these values ([the packages of ui](11-packages.md) says where that stands).

Today a program builds selectors, reads them back, prints them in the text of CSS and asks whether an element matches. `style.Rule` of `ui/style` takes one, with the declarations it gives, but no Document takes such a rule yet.

The example builds a few selectors and says which elements of a lantern shop's page each one picks. Its `main` lays a Document out, tries every group of selectors on it, and prints each selector in the text of CSS, its weight and the names of the elements it picks.

[main.go](../../examples/95-selectors/main.go)

## Begin

`selector.Any()`, `selector.Tag(name)`, `selector.Class(name)` and `selector.ID(name)` each begin a selector: `*`, a tag whatever its case, `.name` and `#name` in CSS.

[begin.go](../../examples/95-selectors/begin.go)

## Narrow

A selector's methods ask for more of the element it picks, and each returns a new selector:

- `Class(name)` and `ID(name)` ask for a class or an id as well;
- `Attr(a)` asks for an attribute, where `a` is `selector.Attr(name)` compared by `Equals`, `Word`, `Dash`, `Starts`, `Ends` or `Contains`, with `CaseInsensitive()` or `CaseSensitive()`;
- `Is`, `Where` and `Not` hold other selectors: the element must match one of the first two, none of the third. `Where` weighs nothing in the selector's weight; `Is` weighs its heaviest;
- `Has(to, selectors...)` asks for an element the selectors pick where `to` says: `selector.Child` and `selector.Descendant` under the element, `selector.Next` and `selector.Later` after it.

[narrow.go](../../examples/95-selectors/narrow.go)

## Join

`Child`, `Descendant`, `Next` and `Later` take another selector and join the two: `>`, a space, `+` and `~` in CSS. The selector they return picks what the one given picks, where the one it was called on stands before it.

[join.go](../../examples/95-selectors/join.go)

## States and places

An element can be asked what it is doing, what it holds and where it stands. There are 43 such methods, and each but `ListBox` is the CSS pseudo-class of its name:

| Kind | Methods |
|---|---|
| What the user does | `Hover`, `Active`, `Focus`, `FocusVisible`, `FocusWithin`, `Target` |
| What is open | `Open`, `Modal`, `PopoverOpen` |
| What a control is | `Enabled`, `Disabled`, `Checked`, `Indeterminate`, `ListBox`, `Default`, `Required`, `Optional`, `ReadOnly`, `ReadWrite` |
| What a field holds | `PlaceholderShown`, `Valid`, `Invalid`, `UserValid`, `UserInvalid`, `InRange`, `OutOfRange` |
| Where it stands | `Root`, `Scope`, `Empty`, `FirstChild`, `LastChild`, `OnlyChild`, `NthChild`, `NthLastChild`, `FirstOfType`, `LastOfType`, `OnlyOfType`, `NthOfType`, `NthLastOfType` |
| What it is in | `Link`, `Lang`, `Dir`, `Heading` |

`NthChild(a, b)`, `NthLastChild`, `NthOfType` and `NthLastOfType` take the `an+b` of CSS: `NthChild(2, 1)` is every odd child, `NthChild(0, 2)` the second. `Lang(tag)` takes a language, `Dir(selector.RTL)` a direction, `Heading(levels...)` the levels of a heading.

`ListBox` has no name in CSS: it picks a select shown as [rows of the page](02-elements/21-select.md#a-listbox-multiple-or-a-size), one with `multiple` or a `size` above 1.

A state is the Document's to know: what is hovered, focused, disabled or checked is set as it lays itself out, so ask `Matches` after `doc.Layout` or a frame. The example does, and an element is never hovered in it, as no pointer is over the page.

[states.go](../../examples/95-selectors/states.go)

## Parts of an element

A selector ends with a part of the elements it picks, as a `PseudoElement`: `Before()` and `After()` for the boxes that `content` fills, `Marker()`, `FirstLine()`, `FirstLetter()`, `Placeholder()`, `Selection()`, `InactiveSelection()` and `Backdrop()`. The parts of a scrollbar (`Scrollbar`, `ScrollbarTrack`, `ScrollbarTrackPiece`, `ScrollbarThumb`, `ScrollbarCorner`, `ScrollbarButton`, `Resizer`) take what the bar can be, `selector.Vertical`, `selector.Hovered` and the like; so do the parts of a slider, a progress bar and a meter. What the element must be is asked before the part, so a part ends the selector: nothing more of the element can be asked after it, and a part has no `Matches`, since it names no element of the page. `Before()` and `After()` give a part with one more word to say, `Marker()`: the marker of the generated box.

[parts.go](../../examples/95-selectors/parts.go)

## A selector is a value

Each method returns a new selector and leaves the one it was called on as it was. A selector can be kept in a variable, shared, and built on again and again; nothing about it changes behind the program's back. Besides `Matches(element)`, a selector reads itself back: `String()` is its text in CSS, `Specificity()` its weight (ids, classes, types), and `Compounds()` and `Combinators()` its parts.

[value.go](../../examples/95-selectors/value.go)

## Try it

[95-selectors](../../examples/95-selectors)
