# A first screen

A program of your own: a window with a screen in it, built from the kit and styled in Go, with a test that plays a person using it. No stylesheet and no CSS text anywhere: the program links no CSS parser.

![A panel holding a title, a field with Ada typed in it, a button, and the greeting Hello, Ada!](first-screen.png "ember · a first screen")

<!-- capture: EMBER_HIDDEN=1 EMBER_CAPTURE=docs/01-getting-started/first-screen.png EMBER_CAPTURE_FRAME=90 EMBER_CAPTURE_TEXT="Ada@10" EMBER_CAPTURE_KEYS="enter:60-63" go run ./examples/61-first-screen -->

## Start the program

You need what [Getting started](README.md#what-you-need) lists: Go, a C compiler and a graphics card WebGPU can draw with. Then make a module for the program and take ember's latest `main`, which this guide describes:

```sh
mkdir hello
cd hello
go mod init example.com/hello
GOPROXY=direct go get github.com/lantervale/ember@main
```

`GOPROXY=direct` asks the repository for its latest `main`, where Go's module proxy can answer with a commit an hour old and the compiler then fails on a name this guide uses (`undefined: ui.OnPointerCancel` is one). In PowerShell, set it first: `$env:GOPROXY = "direct"`, then `go get github.com/lantervale/ember@main`. The last release, v0.2.10, holds the kit and `html` but not all that `main` has added since; once a release holds what the guide shows, a plain `go get github.com/lantervale/ember@latest` is enough.

Save the program below as `main.go` and run `go mod tidy`. The program loads wgpu-native, the WebGPU library, when it starts: one command fetches it, once, into your own caches, where every program run with `go run` or `go build` finds it:

```sh
go run github.com/lantervale/ember/tools/wgpu
```

It checks the archive's checksum, and says where the library is. Run again, it finds it there. A program started without the library says so and gives this command; the other places a game looks are in [Where a game finds the library](README.md#where-a-game-finds-the-library).

Then `go run .` opens the window.

## The first window

`platform.NewWindow` makes the window, an entity, with its title and size; `FixedSize` keeps the player from resizing it. `ember.New().AddEntities(win).MustRun()` starts a World with the window in it and runs until the window closes. The window holds a Document, `win.Add(screen.doc)`, which is the screen.

## The first screen

`kit.NewDocument` makes the Document with the look a program of the kit starts from: the three sets that say what elements look like (the elements' own, the kit's, the controls'), and the kit's colours. A Document made with `ui.NewDocument` draws only what its program tells it to, and the program names those sets itself with `ui.Defaults` ([The Document](../05-ui/01-document.md)). The kit's `Panel`, `Column`, `Row`, `Label`, `TextInput` and `Button` build the nodes, children as arguments, and `kit.Gap` and `kit.Padding` space them. A callback is given to the node with `ui.OnClick` or `ui.OnSubmit`; the field takes the focus at the start with `ui.Attr("autofocus", "")`, so a person can type at once.

## Style in Go

`page()` is the program's own sheet, written in Go and given with `ui.Styles`. A rule is a selector and its properties, each a function of `ui/style`: `style.Display(style.DisplayFlex)` for `display: flex`, `style.Color(style.Hex("#8cc7f2"))` for a colour. The sheet centres the body's content and gives the greeting its blue and its size. A property that has no function is written as text in a sheet with `ember/css`, which a program imports only when it needs it ([the style package](../05-ui/11-packages.md)).

[main.go](../../examples/61-first-screen/main.go)

## Test it

The test builds the same screen in a window with no display, plays a person typing and pressing, and reads the answer from the node: no GPU, no Chrome, a fraction of a second.

[main_test.go](../../examples/61-first-screen/main_test.go)

Save it beside `main.go`, as `main_test.go`, and `go test .` runs it. [Testing UI](../05-ui/09-walkthroughs/08-testing-ui.md) goes further.

## Try it

[61-first-screen](../../examples/61-first-screen)

From the repository, `go run ./examples/61-first-screen` opens the same window. [UI elements](../05-ui/09-walkthroughs/01-ui-elements.md) is the next step: a counter, and what the kit holds.
