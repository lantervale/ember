# 0307. A program's own look and fonts are given in Go

- Status: Accepted
- Date: 2026-12-25
- Area: api
- Owner: user

## Context

A program that writes its look in Go still needed CSS text for two things. A font file reached a Document only through `@font-face`. And its typed rules went in by `ui.Defaults`, at the rank of ember's own look, where the heavier selector wins: a game's `.button` lost to ember's `button:disabled`.

## Decision

- **`ui.Styles(sheets…)` gives a program's own typed sheets**, at the rank of `css.CSS` and `css.Stylesheet`. The three stand in the order they are given: at the same weight the later wins.
- **Its rules beat every set of `ui.Defaults`, whatever their weight.** What they say nothing of stays as the sets have it: a button given a background keeps ember's corners.
- **`ui.Defaults` is what elements look like before the program says anything.** It stays under every sheet, wherever it stands among the options.
- **Such a sheet is one of the Document's**, as a text one: `StyleSheets` lists it, and it can be disabled, removed or changed rule by rule. A change is that Document's alone, though many share the sheet.
- **`ui.FontFace(family, files, file)` gives one font file under a family name**, as an `@font-face` with nothing else said. A file that is missing is a warning, as there. It comes in a pull request of its own.

## Alternatives

- **In `ui.Defaults`, a later set always beats an earlier one:** no new name, but it changes ember's own look, whose sets lean on the weight of their rules, and text would still beat Go, so a program would have to move all its sheets at once.
- **Heavier rules in the program:** each case was found by comparing pictures, and a new control may bring another.
- **`ui.Fonts(files, faces…)` with all that `@font-face` says:** two names for weights and ranges no program of ours uses. They can come later as options after the file.
- **The name `ui.Font`:** it is the old `font` element's.
- **The name `ui.LoadFontFace`:** every `Load…` of ember reads at the call and returns an error, and this is an option of a Document.
- **A font among the rules of a `style.Sheet`:** a typed sheet has no files.

## Consequences

A program moves its sheets from text to Go one at a time and looks the same. The guide has to say which option is for what.
