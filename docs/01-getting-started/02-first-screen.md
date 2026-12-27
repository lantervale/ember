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
go get github.com/lantervale/ember@main
```

The program loads wgpu-native, the WebGPU library, when it starts. ember's own script fetches it; run it from the module cache, and ask it to put the library in a folder of yours:

```sh
EMBER_WGPU_FETCH_INTO=$PWD/wgpu \
  sh "$(go list -m -f '{{.Dir}}' github.com/lantervale/ember)/internal/wgpu/scripts/fetch.sh"
```

It writes `wgpu/<os>-<arch>/`, with `libwgpu_native.dylib` on macOS, `libwgpu_native.so` on Linux and `wgpu_native.dll` on Windows. Tell the program where it is, on macOS for instance (the other places a game looks are in [Where a game finds the library](README.md#where-a-game-finds-the-library)):

```sh
export EMBER_WGPU_LIB=$PWD/wgpu/darwin-arm64/libwgpu_native.dylib
```

Save the program below as `main.go`, run `go mod tidy`, and `go run .` opens the window.

## The first window

`platform.NewWindow` makes the window, an entity, with its title and size; `FixedSize` keeps the player from resizing it. `ember.New().AddEntities(win).MustRun()` starts a World with the window in it and runs until the window closes. The window holds a Document, `win.Add(screen.doc)`, which is the screen.

## The first screen

A Document draws only what its program tells it to: `ui.Defaults` names the three sets that say what elements look like (the elements' own, the kit's, the controls'), and `kit.Theme()` gives the kit its colours. The kit's `Panel`, `Column`, `Row`, `Label`, `TextInput` and `Button` build the nodes, children as arguments, and `kit.Gap` and `kit.Padding` space them. A callback is given to the node with `ui.OnClick` or `ui.OnSubmit`; the field takes the focus at the start with `ui.Attr("autofocus", "")`, so a person can type at once.

## Style in Go

`page()` is the program's own sheet, written in Go and given with `ui.Styles`. A rule is a selector and its properties, each a function of `ui/style`: `style.Display(style.DisplayFlex)` for `display: flex`, `style.Color(style.Hex("#8cc7f2"))` for a colour. The sheet centres the body's content and gives the greeting its blue and its size. A property that has no function is written as text in a sheet with `ember/css`, which a program imports only when it needs it ([the style package](../05-ui/11-packages.md)).

[main.go](../../examples/61-first-screen/main.go)

## Test it

The test builds the same screen in a window with no display, plays a person typing and pressing, and reads the answer from the node: no GPU, no Chrome, a fraction of a second.

[main_test.go](../../examples/61-first-screen/main_test.go)

`go test .` runs it. [Testing UI](../05-ui/09-walkthroughs/08-testing-ui.md) goes further.

## Try it

[61-first-screen](../../examples/61-first-screen)

From the repository, `go run ./examples/61-first-screen` opens the same window. [UI elements](../05-ui/09-walkthroughs/01-ui-elements.md) is the next step: a counter, and what the kit holds.
