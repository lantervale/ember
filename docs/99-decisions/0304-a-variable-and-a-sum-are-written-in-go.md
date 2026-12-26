# 0304. A variable and a sum are written in Go

- Status: Accepted. Built by ember#1262 (the variable) and ember#1293 (the sum).
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

A rule written in Go (decision 0299) cannot say `var()` or `calc()`. The kit's last rules stay CSS text for these two, so a program with the kit carries the parser. Merlin said yes to both on 25 December; they are built after the cut (ember#1250).

## Decision

- **A variable is declared once, with its first value, which gives its kind:** `var Accent = style.Custom("accent-color", style.Hex("#ffce76"))`. `style.Var(Accent)` reads it, `style.Set(Accent, style.Hex("#ff9a3c"))` sets it in a rule or in `ui.Styled`. A value of another kind does not compile. Where nothing sets it, it is its first value.
- **`style.Set` takes a value of the kind and nothing else:** `func Set[T any](v *Variable[T], value T) Declaration`. A variable set from another, `style.Set(Accent, style.Var(Other))`, does not compile, so typed variables cannot form a cycle; nor does a keyword of the cascade. It can be opened later, not closed.
- **A variable holds a colour or a size to begin with**, all the kit's own hold. `Custom` takes no other kind until `ui/css` reads and writes one: opening it breaks no program.
- **A variable behaves as an `@property` of its kind.** It is settled on the element that sets it: `style.Em(2)` set where the font is 10 pixels is 20 pixels for everything below, whatever its own font. An exported page writes the `@property` rule.
- **It is the custom property `--accent-color`**, inherited and overridden as one. `var(--accent-color)` in a sheet reads what Go set.
- **A sheet may set it too, and its text is read as the variable's kind** on the element that sets it. Text of another kind leaves the inherited value. For that a Document learns its variables from the rules it is given and from `ui.Styled` and `ui.SetStyled`. A kind `@property` has no syntax for, such as shadows, is read as a property that takes it.
- **One name has one kind in a Document.** The variable written in Go wins over a sheet's `@property`, as `css.RegisterProperty` does, and that one is refused a name a variable holds. Of two Go variables of one name and two kinds, the first the Document learns keeps it, and the other reads its own first value. Each is a warning.
- **The engine sets a typed variable itself**, without the language, before the text ones. An element keeps a pointer to the settled value, never the value: the maps of two elements are compared, and Go panics on comparing a value that holds a slice, such as a list of shadows. Two pointers that differ are compared by what they hold, or everything below would be styled again. A value that reads nothing of the element is the declaration's own, shared by every element it applies to.
- **`style.Var` is a late value**, settled and shared as `var()` is today. The variable keeps the one it gives, so giving it again changes nothing.
- **A value made of a variable is a function of it:** `style.VarInto(Accent, func(c style.AnyColor) []style.Shadow { … })`. Three of the kit's rules need it, two shadows in a variable's colour and a grid column as wide as one. It takes one variable: a sum of one fits, a sum of two stays CSS. Each call makes a new late value, so what gives it to `ui.SetStyled` every frame keeps it.
- **`style.Into(late, …)` is the same for a function given the late value**, `style.Var(Accent)`, and not the variable. `kit.Glow` takes a colour or `style.Var` of one, as `kit.ColorRect` does, and makes its shadow of either.
- **That function only builds, it never asks what its variable holds.** It is called with a stand-in too, whose value is written with `var()`: an exported page and the inspector's rules say `box-shadow: var(--accent-color) 0px 0px 0px 3px inset`, and the page follows its variable.
- **`style.Sum(style.Percent(100), style.Px(-40))` is `calc(100% - 40px)`**, a `style.Size` like any other. Below 0 it counts as 0 where a property takes nothing there, as `calc()` does and `style.Px(-30)` does not; a variable set to a sum holds the length it came to, as an `@property` does. It adds lengths and percentages; given a keyword such as `style.Auto` it panics, as `style.Hex` does on what is no colour. A variable may hold a keyword, from Go or from a sheet: a sum of it in `style.VarInto` does not panic, it leaves the property unset, as `calc()` does.

## Cost

Measured with a throwaway build: 1,000 elements, five colours each, set by a theme above them. Allocations are the same on each run.

| | Typed | `var()` in text | No variable |
|---|---|---|---|
| First layout | 5,526 allocations, 4,602,004 B | 5,545, 4,603,105 B | 5,494, 4,599,805 B |
| Switching the theme, once each has shown | 26, 56,615 B | 26, 56,622 B | |
| One sum | 0, 0 B | | |

Times are within the noise of text's. That build kept the values as written, all of them colours.

The build of `Custom`, `Var` and `Set` (ember#1250) measured the rest, on 1,000 lines that read one size, 100 panels round them:

| | Allocations | Bytes |
|---|---|---|
| A new value each frame on their root, in pixels | 6,740 | 4,805,762 |
| In `em` | 6,807 | 4,811,211 |
| As `var()` in text | 6,692 | 4,787,133 |
| The same value again | 8 | 2,162 |
| First layout, each panel setting it in pixels | 6,966 | 5,003,319 |
| In `em` | 7,050 | 5,021,159 |
| Set by a sheet, read in Go | 7,051 | 5,013,718 |
| Set and read in text | 6,994 | 5,013,341 |
| A page already laid out learning a variable from an element | 2,523 | 461,490 |

A variable no rule names, only an element, has the page styled again whole, once.

`style.VarInto` and `style.Sum`, on 1,000 lines:

| | Go | Text |
|---|---|---|
| A shadow in a variable's colour, a new colour each frame | 75 allocations, 75,609 B | 95 to 106, 82,057 to 86,804 B |
| First layout, each as wide as a sum | 4,471, 4,641,297 B | 4,514, 4,652,273 B |
| One element given its value each frame, the declaration kept | 18, 15,619 B | |
| The same, made anew each frame | 59, 27,208 B | |

## Alternatives

- **The value kept as written, each reader settling its own `em`**, as a property no `@property` registers: less work in the engine, but `1em` would be a different length on each element that reads it.
- **Sheet text read where the variable is used**, with no list of variables in the Document: simpler, but a wrong value could only fall back to the first one, as the element no longer knows what it inherited.
- **A colour that names a variable, for the shadows alone:** each kind of value would need its own.
- **Go constants in place of variables:** a theme could not recolour part of a window.
- **`style.Calc` with products, `min()`, `max()` and `clamp()`:** neither the kit nor the game uses them. They stay in CSS.

## Consequences

The kit's rules can leave CSS text, and a theme is checked by the compiler. On an element, the inspector shows what a function of a variable gave there, not the variable. A program with sheets of its own keeps the parser whatever it writes here.
