# The rewrite tool

Status: **built, one kind of rule at a time** ([ember#870](https://github.com/lantervale/ember/issues/870)). It is run for real by the phases of [ember without CSS](https://github.com/lantervale/ember/issues/867) that need it, not before.

`tools/rewrite` makes the mechanical changes of that plan: a name that leaves a package is renamed everywhere it is used, with the imports that go with it. ember, the game and light are rewritten by the same tool, so the three end up the same, and nobody edits call sites by hand.

## Run it

From ember's folder, on any module's folder:

```sh
go run ./tools/rewrite                                  # lists the rules
go run ./tools/rewrite -rule elements .                 # ember: reports, changes nothing
go run ./tools/rewrite -rule text,elements ../lantervale ../light   # the game and light
go run ./tools/rewrite -w -rule elements .              # writes
```

It prints each file with how many references moved in it, then what it left, then a total. It exits with 0 when nothing is left, 1 when something is, and 2 when it could not run; then it has written nothing.

The game and light need the version of ember that has the names' new home, through their pin or the workspace's `go.work`.

## The rules

| Rule | What it does |
|---|---|
| `text` | What takes CSS text leaves `ui` for `css`: `ui.Style`, `ui.CSS` and `ui.Stylesheet` are `css.Style`, `css.CSS` and `css.Stylesheet`. |
| `elements` | The 92 element constructors leave `ui` for `html`: `ui.Div` is `html.Div`. |

Rules run alone or together. They are a table, `tools/rewrite/rules.go`: a rule is a name, the package the names leave, the one they go to, and the names. The names are those of decision 0299.

Still to come: import paths (`ui/css` to `css`, `ui/kit` to `kit`, `ui/internal/style` to `ui/internal/computed`), methods that become functions (`node.SetStyle`), and the Go code in Markdown.

## What it can be trusted with

- **It reads types, not text.** A variable called `ui`, a comment or a string is never taken for the package.
- **Every file counts**: other systems, build tags, tests, and generators tagged `ignore`. It finds the builds that together hold every file, and needs no compiler for them.
- **Only what moves changes.** The rest of a file keeps its layout, and a file gofmt accepted still is.
- **Names never clash.** Where `html` or `css` already means something else, the new import is called `emberhtml` or `embercss`; where the file already imports the package, its name for it is used.
- **Running it again changes nothing.**
- **It refuses rather than guesses**: a file to rewrite that does not type-check, or, with `-w`, a new home that does not have the names yet.

## What it leaves

A reference it cannot rewrite is listed with its place and the reason:

- a package the new home imports cannot import it back. `ui`'s own files and its internal tests are the case: `html` and `css` import `ui`;
- a name used through a dot import.

It does not touch comments, nor lines that become longer than the linter's 120 characters.
