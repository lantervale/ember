# 0321. A control carries its style, and the program wins over it

- Status: Accepted. Merlin has the whole kit written with `style.New`, named `ui.BaseStyle`, and has a style ask its element's parent, that one alone (ember#1652, 27 December 2026).
- Date: 2026-12-27
- Area: api
- Owner: user

## Context

The kit is a sheet: a control has a class, and a rule names the class. The look is far from the control, its states are selectors, and a program that wants a button of its own must write a selector that weighs more than the kit's.

## Decision

- **`style.New(…)` is a style many elements take as one.** It holds settings, `style.When(condition, …)` for what changes in a state, and other styles it builds on. It is made once, in a variable of the package.
- **The last one written that holds wins.** A style has no weights: what always holds comes first, then the states in the order that matters, such as disabled last.
- **A condition asks about the element alone**: a state (hovered, pressed, focus shown, focused, checked, disabled), an attribute, or its place among its siblings (first, last, every second). A change of any of them has the element styled again already, so a style adds nothing to track. What stands above an element reaches it by a variable, which a `When` may set, or by what follows.
- **`style.Parent(condition)` asks the same of the element directly above**: a cell of a selected row. It never looks further up, so a table inside a selected row has cells of its own, where a variable reaches them too. `style.Parent(style.Parent(…))` asks two levels up. An element with no parent is never what it asks.
- **`style.Placeholder(…)` holds settings for the text an empty field shows**, as `::placeholder` does in a sheet: its color and its opacity. They keep the rank of the style they stand in, so a rule for `::placeholder` wins over a base style's and loses to `ui.Styled`'s. Any other setting in it is refused with a warning.
- **`ui.Styled` takes a style** as it takes a setting, at the rank it had.
- **`ui.BaseStyle` gives a control the look its kit made for it.** It wins over `ui.Defaults` and loses to all the program says: any rule of any sheet, any class, `ui.Styled`, the `style` attribute, whatever the weights. `!important` in it counts for nothing more. Of two on one element the later wins, property by property, so a control builds on another.
- **A variable is still not set from another** (0304). A selected row cannot hand its cells a colour the program may set, only a fixed one; whether to open that is asked with this decision.
- **`style.CustomFrom(name, other)` is a variable that is `other` until something sets it**, wherever it is read: `var(--name, var(--other))`. A kit gives a control its own colour without cutting it from the theme's.

## Cost

An element keeps the style itself, not a copy of its declarations, so elements alike are found in the cache of computed styles (0285) as those of one class are. A thousand buttons, by a class and by a style:

| | Class | Style |
|---|---|---|
| First layout | 19,550 allocations, 11,939,933 B | 15,549, 11,883,901 B |
| One button hovered | 35, 29,275 B | 34, 29,243 B |

An element whose children ask it something keeps what it answered. Its children are styled again when an answer turns, and only then: a row hovered costs its cells nothing where they ask whether it is selected. One row hovered of two hundred, of eight cells each:

| | Allocations | Bytes |
|---|---|---|
| Its cells turn by a variable the row sets | 38 | 24,001 |
| Its cells ask the row (`style.Parent`) | 33 | 22,975 |
| Its cells ask something else of the row | 22 | 11,277 |

Times are within the noise of each other on a busy machine (`BenchmarkAThousandButtons`, `BenchmarkAHoveredRow`).

## Alternatives

- **The base style as a rule of a sheet**, with a class made for it: no new rank, but the program's rule has to weigh more, which is what this ends.
- **The base style at the rank of `ui.Styled`**, given first: a class of the program would lose to the kit.
- **Any element above as the one asked**, not the parent alone: a style would leak into what a control holds, as the variable does, and each change would be looked for in all that stands under it.
- **Any selector as a condition:** a style would have to be tracked as a sheet is, and would again depend on where the element stands.

## Consequences

A kit without a sheet can move control by control: a rule left in its sheet for a control that moved wins over the control's own style, so a test looks for such rules. A style has no place for a pseudo-element, a media query or a keyframe; they stay in sheets until a control needs one. An exported page writes the base styles with their conditions, in a layer between the default look and the program's sheets; a style given by `ui.Styled` is in its `style` attribute, as it is at that moment.
