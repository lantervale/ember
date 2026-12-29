# The rewrite tool

Status: **built** ([ember#870](https://github.com/lantervale/ember/issues/870)). It is run for real by the phases of [ember without CSS](https://github.com/lantervale/ember/issues/867) that need it, not before.

`tools/rewrite` makes the mechanical changes of that plan: a name that leaves a package, or a package that changes folder, is renamed everywhere it is used, with the imports that go with it. ember, the game and light are rewritten by the same tool, so the three end up the same, and nobody edits call sites by hand.

## Run it

From ember's folder, on any module's folder:

```sh
go run ./tools/rewrite                                  # lists the rules
go run ./tools/rewrite -rule elements .                 # ember: reports, changes nothing
go run ./tools/rewrite -rule text,elements ../lantervale ../light   # the game and light
go run ./tools/rewrite -w -rule elements .              # writes
```

It prints each file with how many references moved in it, then what it left, then a total. It exits with 0 when all is done, 1 when something is left to do by hand, and 2 when it could not run; then it has written nothing.

The game and light need the version of ember that has the names' new home, through their pin or the workspace's `go.work`. That version may have dropped the old folder already: their imports of it are still understood.

## The rules

| Rule | What it does |
|---|---|
| `computed` | The folder `ui/internal/style` is `ui/internal/computed`: `style.Style` is `computed.Style`. |
| `outline` | The folder `ui/internal/outline` is `internal/outline`, the first of the engine's packages to leave `ui`. |
| `orient` | The folder `ui/internal/orient` is `internal/orient`. |
| `computed-internal`, `dom` | The folders `ui/internal/computed` and `ui/internal/dom` are `internal/computed` and `internal/dom`: run together, as `dom` imports `computed`. |
| `values`, `counterstyles`, `fontfaces`, `conditions`, `selectors`, `rules` | The last of the engine's folders leave `ui/internal` for `internal`: run together, as they import each other. |
| `css` | The folder `ui/css` went into the package `css`, which existed: a merge, [below](#a-folder-into-a-package-that-exists) (ember#1329). |
| `kit` | The folder `ui/kit` is `kit`. |
| `text` | What takes or gives CSS text leaves `ui` for `css`. Functions: `ui.Style`, `ui.CSS` and `ui.Stylesheet` are `css.Style`, `css.CSS` and `css.Stylesheet`. Methods become functions: `n.SetStyle(s)` is `css.SetStyle(n, s)`, and so are a Document's `AddSheet`, `InsertSheet`, `ComputedStyle`, `ComputedValue`, `ComputedValueBeforeLayout` and `ComputedPseudoValue`, and a Sheet's `Replace`, `InsertRule`, `SetMedia` and `Text`. So does what reads, fetches or inspects a sheet: `PrepareSheet`, `PreparedSheet`, `CSSPrepared`, `FetchSheets`, `SheetFetcher`, `KeepParsedSheets`, `KeptSheets`, and a Document's `AddPrepared`, `InsertPrepared`, `MatchedRules`, `RegisterProperty`, `RegisteredProperties` and `Animate`. Three change name, where `css` has another meaning for it: `ui.Media(q)` is `css.InMedia(q)`, `sheet.Media()` is `css.MediaText(sheet)`, `ui.Keyframe` is `css.ScriptKeyframe`. A Sheet's `Rule` and `Rules`, and `n.Style()`, stay. |
| `elements` | The 96 constructors named after a tag leave `ui` for `html`: `ui.Div` is `html.Div`, `ui.Canvas` is `html.Canvas`. `ui.Element` stays. |
| `remove` | A node is taken out by a call on it: `parent.Remove(child)` is `child.Remove()` (ember#1656). |
| `box` | A page says where its nodes are: `n.Box()` is `doc.BorderBox(n)`, for the one Document at hand (ember#1995). |
| `node` | A node has the methods an app needs: `n.Tag()` and `n.Tag().String()` are `n.TagName()`, `n.SetID(id)` is `n.SetAttr("id", id)`. `Walk`, `Style`, `Classes`, `Index`, `Attrs`, `Markup`, `SetMarkup`, `ExactNames`, `SetExactNames` and `Behaviour` are listed for a person, each with what to write (ember#1656). |

Rules run alone or together. They are a table, `tools/rewrite/rules.go`: a rule is a name, the package the names leave, the one they go to, and the names. A method is written `Type.Method`; it becomes a function that takes its receiver first. A method in `OnArgument` stays where it is and is called on what it took, `parent.Remove(child)` as `child.Remove()`: the variable that held the parent may be left without a use, which the compiler says. A rule with neither moves the whole folder: the folder itself, its package's name, and every import of it and of what is under it. The names are those of decision 0299.

**`remove` is run on a module before its pin moves** to an ember where `Remove` takes nothing: from then on the module no longer type-checks, and the tool refuses it. It builds again once the pin has moved.

**`text` is run on a module before the module takes the cut**, on an ember where `ui` still has these names: once they are gone, the module no longer type-checks and the tool refuses it. `css` had them all before the cut, so the changed module builds on both sides of it.

`kit` cannot build outside `ui` while it imports `ui/internal`: it waits for phase 8.

### A folder into a package that exists

A folder rule with a `Merge` moves its files one by one beside those of the package that is there, so that git follows each. It runs alone. The two packages become one:

- **What only passed a name on goes**: in the destination, an alias, a constant or a function of the same name whose body is one call with its own arguments. A file left with nothing is removed. A function that does more stays.
- **One import is left of the two**, under the package's name, `css`, or `embercss` where something nearer has that name. In the package itself the import goes, and the name before each use with it. Its external tests, as any other package, keep the one.
- **A clash is told to the rule**: `Files` and `Names` give another name to the files and the unexported names of the destination that meet one that comes. The run finds the others, names of every build and of the tests included: it lists them, and with `-w` refuses to write.
- **A path that climbs to the module's folder**, `"../../docs"` or `Join("..", "..", "docs")`, is cut to the new depth.

It lists, for a person to settle, before or after the run:

- an import of an `internal` package the new place may not have;
- a package the destination imports, itself or by others, whose tests import the folder: they would make a circle;
- another path that climbs out of the folder;
- a page whose code imports both packages.

## What it can be trusted with

- **It reads types, not text.** A variable called `ui`, a comment or a string is never taken for the package.
- **Every file counts**: other systems, build tags, tests, and generators tagged `ignore`. It finds the builds that together hold every file, and needs no compiler for them.
- **Only what moves changes.** The rest of a file keeps its layout, and a file gofmt accepted still is.
- **Names never clash.** Where `html` or `css` already means something else, in any build of the package, the new import is called `emberhtml` or `embercss`; where the file already imports the package, its name for it is used.
- **Running it again changes nothing.**
- **It refuses rather than guesses**: a file to rewrite that does not type-check, or, with `-w`, a new home that does not have the names yet.

## In Markdown

A rule also rewrites the Go code in a module's pages: blocks marked `go`, and code between backquotes. Such code is seldom whole, so it is read without types: `ui.Div` is ember's `ui` unless the code gives `ui` another meaning. A block with imports gets its imports changed too. A method many types have, such as `Text`, is only rewritten on something called after its type: `sheet.Text()`.

Decision records are not touched: each says what was decided with the names of its day.

## What it leaves

A reference it cannot rewrite is listed with its place and the reason:

- a package the new home imports cannot import it back;
- a name used through a dot import;
- a method used as a value, not called;
- in a merge, what the section above lists;
- a folder that moves, named in a string, a comment, a page or a script: what stands there may be about a file that went elsewhere;
- in a page, a method called on anything but a name, and code where `ui`, or the name of the new home, is also a variable, and blocks that are not Go.

`ui`'s own files and internal tests are listed apart, as `stays`, and do not make the run fail: `html` and `css` import `ui`, so it uses its own names until the last pull request moves the code itself.

Comments are not changed, but for the one that presents a package.

**Long lines are not wrapped.** The new names are often longer, so some lines pass the linter's 120 characters: 200 or so in phase 2. The tool lists each one it made too long, once, in the run that writes it; where to break it is a person's choice. Commit the tool's run first, and wrap in a commit after it, so that other branches can take the run by itself. The linter alone is not enough to find them: it stops at 50 findings of a kind.
