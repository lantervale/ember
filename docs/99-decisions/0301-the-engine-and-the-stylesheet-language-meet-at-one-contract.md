# 0301. The engine and the stylesheet language meet at one contract

- Status: Accepted
- Date: 2026-12-24
- Area: core
- Owner: engine

## Context

Decision 0299 has the engine style an element without the CSS language. Some of what the engine works out is still text in a page's sheet: a custom property, a style attribute, a tactic that turns `anchor(top)`. The two halves need a border that keeps the engine from naming the language, and the language from reaching into the engine's working state.

## Decision

- **The language imports the engine, never the reverse.** Where the engine needs the language, it declares a small interface with an answer of its own that does nothing, and the language plugs itself in as the program starts. There are five:

| Plug | What the engine asks | Without the language |
| --- | --- | --- |
| custom properties | the ones an element declares, worked out | it has those it inherits |
| registered properties | what the page's `@property` rules and scripts define | none is |
| style attribute | the declarations its text holds | it says nothing |
| try tactics | the declarations of an element, turned | a fallback with a tactic is left out |
| image text | an image as the inspector writes it | none is kept |

- **The language asks an element through questions**: its units, its scheme, a custom property, an attribute, its place among its siblings. The element notes what was asked, so a style that read an answer of its own is shared with no other element.
- **Reading a value back** (the inspector, a try tactic) goes through one type, the read of an element. It places a value in a copy of the style and gives the result. The engine's working context stays private to it.
- All of these are names of packages under `ember/internal`. None is part of ember's public API.

## Alternatives

- The language hands the engine a table of functions: one value to pass around, but every caller sees all of it, and a missing function is a crash where an answer that does nothing is a program without CSS.
- Export the working context: nothing to write, but each field becomes something the language may read or change, and the engine could no longer change how it styles.
- Pass the language to each Document: two Documents could differ, which nothing asks for, and every function between the Document and the element would carry it.

## Consequences

A program that does not import the language runs, and styles from Go only. A new need of either half shows as a change to one of these interfaces, in review. An answer asked through an interface can cost an allocation, so what is asked for each length measured is a method of the read itself.
