# 0304. A variable and a sum are written in Go

- Status: Accepted
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

A rule written in Go (decision 0299) cannot say `var()` or `calc()`. The kit's last rules stay CSS text for these two, so a program with the kit carries the parser. Merlin said yes to both on 25 December; they are built after the cut (ember#1250).

## Decision

- **A variable is declared once, with its first value, which gives its kind:** `var Accent = style.Custom("accent-color", style.Hex("#ffce76"))`. `style.Var(Accent)` reads it, `style.Set(Accent, style.Hex("#ff9a3c"))` sets it in a rule or in `ui.Styled`. A value of another kind does not compile. Where nothing sets it, it is its first value.
- **`style.Set` takes a value of the kind and nothing else:** `func Set[T any](v *Variable[T], value T) Declaration`. A variable set from another, `style.Set(Accent, style.Var(Other))`, does not compile, so typed variables cannot form a cycle; nor does a keyword of the cascade. It can be opened later, not closed.
- **An `em` or `style.CurrentColor` in a variable is the reader's**, as in a custom property no `@property` registers, whether Go or a sheet set it. An exported page says the same.
- **It is the custom property `--accent-color`**, inherited and overridden as one. `var(--accent-color)` in a sheet reads what Go set.
- **A sheet may set it too, and its text is read as the variable's kind.** Text of another kind leaves the inherited value, as `@property` does; that is all it takes of `@property`. For that a Document learns its variables from the rules it is given.
- **The engine sets a typed variable itself**, without the language. An element keeps a pointer to the declaration, never the value: the maps of two elements are compared, and Go panics on comparing a value that holds a slice, such as a list of shadows.
- **`style.Var` is a late value**, settled and shared as `var()` is today. Nothing else of the cascade changes.
- **A value made of a variable is a function of it:** `style.VarInto(Accent, func(c style.AnyColor) []style.Shadow { … })`. Three of the kit's rules need it, two shadows in a variable's colour and a grid column as wide as one. It also gives a sum with a variable in it.
- **`style.Sum(style.Percent(100), style.Px(-40))` is `calc(100% - 40px)`**, a `style.Size` like any other. It adds lengths and percentages; given a keyword such as `style.Auto` it panics, as `style.Hex` does on what is no colour.

## Cost

Measured with a throwaway build: 1,000 elements, five colours each, set by a theme above them. Allocations are the same on each run.

| | Typed | `var()` in text | No variable |
|---|---|---|---|
| First layout | 5,526 allocations, 4,602,004 B | 5,545, 4,603,105 B | 5,494, 4,599,805 B |
| Switching the theme, once each has shown | 26, 56,615 B | 26, 56,622 B | |
| One sum | 0, 0 B | | |

Times are within the noise of text's. Not measured: a variable given a new value each frame, and a Document that learns its variables. `style.VarInto` was not in the build either. The pull requests that build them measure all three.

## Alternatives

- **Sheet text read where the variable is used**, with no list of variables in the Document: simpler, but a wrong value could only fall back to the first one, as the element no longer knows what it inherited.
- **A colour that names a variable, for the shadows alone:** each kind of value would need its own.
- **Go constants in place of variables:** a theme could not recolour part of a window.
- **`style.Calc` with products, `min()`, `max()` and `clamp()`:** neither the kit nor the game uses them. They stay in CSS.

## Consequences

The kit's rules can leave CSS text, and a theme is checked by the compiler. The inspector cannot show what a function of a variable is made of, only what it gave. A program with sheets of its own keeps the parser whatever it writes here.
