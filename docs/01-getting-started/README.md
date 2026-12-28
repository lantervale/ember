# Getting started

ember is a Go game engine. A game is plain Go: entities are structs, systems are small objects, and the same World runs in a window or headless.

This page gets an example running, then shows how to ship a game and run it in the browser.

**This guide shows ember's `main`.** The last release, v0.2.10, holds `ember/kit` and `ember/html` but not what `main` has added since, so a name the guide uses may not be in it (`undefined: ui.OnPointerCancel` is one). In a program of your own, take `main` with `GOPROXY=direct go get github.com/lantervale/ember@main`: Go's module proxy can lag `main` by an hour, and an older copy fails on a name the guide uses, where `GOPROXY=direct` asks the repository itself; [A first screen](02-first-screen.md) begins there.

## What you need

- **Go 1.27.0** or later.
- **A C compiler** for the windowed build, which reaches GLFW and WebGPU through cgo. On macOS: `xcode-select --install`.
- **A graphics card WebGPU can draw with:**
  - macOS: Metal.
  - Windows: Direct3D 12, Vulkan, or else OpenGL.
  - Linux: Vulkan, or OpenGL ES where there's no Vulkan driver. Either way, install the Vulkan loader (`libvulkan1`).
- **The WebGPU library**, wgpu-native, which ember opens when it starts. `go run github.com/lantervale/ember/tools/wgpu` fetches it once for every program you write, and `task wgpu` does it for ember's own examples; a built game ships it beside its executable.

A server needs neither the compiler nor the library: the packages it uses are pure Go and build with `CGO_ENABLED=0`.

## Run the examples

Clone the repository, fetch the WebGPU library once, and run an example from the repository's folder:

```sh
git clone https://github.com/lantervale/ember
cd ember
go run ./tools/wgpu
go run ./examples/01-hello-cube
```

`go run ./tools/wgpu` puts the library in your own caches, where every program run with `go run` finds it, on any system. `task wgpu` puts it in the source tree instead, and needs [Task](https://taskfile.dev) (`brew install go-task`), which ember's own commands, `task package` among them, use too.

Each page shows its example's source as it is in `examples`, included when the site is built, so the code you read is the code you run.

Start with [Hello cube](01-hello-cube.md), then [The World](../02-world/README.md).

To write a program of your own with a screen in it, [A first screen](02-first-screen.md) starts from an empty folder.

## Ship a game

On a Mac, in the folder of a program of your own, one command makes it an app to give to others:

```sh
go run github.com/lantervale/ember/tools/package
```

It writes `dist/<name>-darwin-<arch>/<name>.app`, which holds the program and the WebGPU library, runs on macOS 11 and later, and opens with a double click. `-name`, `-id com.example.notes` and `-version 1.2` say what it is called, `-arch amd64` makes it for an Intel Mac, and a folder at the end names a main package elsewhere, `./cmd/notes`.

With `-web`, the same command makes a page for the browser, on any system:

```sh
go run github.com/lantervale/ember/tools/package -web
python3 -m http.server -d dist/<name>-web 8000
```

Open <http://localhost:8000> to try it (the command prints this line with a port that is free), then put the folder on any web server that serves https, one that compresses what it sends if you can: the first screen is 32 MB, 8 compressed. [Run in the browser](#run-in-the-browser) says what the browser needs.

In ember's own clone, `task package` builds a game into `dist/` with its WebGPU library beside it, for the three systems:

```sh
task package PKG=./examples/23-sprites NAME=sprites
```

Set `GOOS` and `GOARCH` to build for another system.

| System | What `dist/` holds | To know |
|---|---|---|
| macOS | `sprites-darwin-<arch>/sprites.app`: the game in `Contents/MacOS`, `libwgpu_native.dylib` in `Contents/Frameworks`, and its `Info.plist` | The arch is in the folder name, so arm64 and amd64 builds don't overwrite each other. The app is signed ad hoc: it runs on the machine that built it, and a copy downloaded elsewhere shows Gatekeeper's warning until it is signed with a Developer ID and notarized. |
| Windows | `sprites-windows-<arch>/`: `sprites.exe`, a windowed build with no console, beside `wgpu_native.dll` | It builds from macOS too, with the Windows C compiler named in `CC`, or else mingw-w64 for amd64 (`brew install mingw-w64`) and zig for arm64 (`brew install zig`), since mingw-w64 has no arm64 compiler. |
| Linux | `sprites-linux-<arch>/`: the game beside `libwgpu_native.so` | It builds on Linux, with GLFW's X11 and Wayland headers and `libvulkan-dev`. The game links the Vulkan loader rather than OpenGL, so players need `libvulkan1`, even on a card that draws through OpenGL ES; nearly every desktop distribution has it. |

### Where a game finds the library

A game looks for wgpu-native in this order:

1. the path in `EMBER_WGPU_LIB`;
2. beside its executable;
3. in a macOS app's `Contents/Frameworks`, in an iOS app's `Frameworks`;
4. in the source tree, where `task wgpu` put it (not for a build made with `-trimpath`);
5. in your own caches, where `go run github.com/lantervale/ember/tools/wgpu` put it, a folder for each version.

Run a game with `EMBER_STATS=1` to see what it drew with: when it quits, it prints a line such as `graphics: WebGPU (wgpu-native 29.0.0.0, Metal)` and the graphics card.

## Run on an iPhone

A program made with ember builds as an iOS app, on a Mac with Xcode. Its `main` stays the same ([decision 0313](../99-decisions/0313-on-a-phone-a-program-is-one-view-and-the-first-finger-its-pointer.md)).

`task package:ios PKG=./examples/17-controls NAME=controls` makes the app for the simulator, in `dist/controls-ios-simulator`. With a simulator started from Xcode:

```sh
xcrun simctl install booted dist/controls-ios-simulator/controls.app
xcrun simctl launch --console booted dev.ember.controls
```

`DEVICE=phone` makes it for a phone, which takes only an app signed with an Apple account: `SIGN_AS` names the certificate, `PROFILE` the provisioning profile's file.

The window fills the screen, whatever size the program asks for. A finger is the pointer and its left button, and every finger is one of the [touches](../08-input/06-touch.md).

A phone has no title bar, and its notch and home bar cover a part of the window. A program asks whether there is a mouse, and keeps clear of what is covered:

```go
style.Rule(
	selector.ID("menu"),
	style.PaddingTop(style.SafeTop()),
	style.PaddingBottom(style.SafeBottom()),
).When(media.Not(media.CanHover()))
```

`17-controls` fills a phone's screen that way ([phone.go](../../examples/17-controls/phone.go)). In CSS, these are `@media (any-hover: none)` and `env(safe-area-inset-top)`.

A finger scrolls what is under it, and throws it ([Touch](../08-input/06-touch.md#a-finger-on-a-page)).

The phone's keyboard comes up while a text field has the caret, and goes with it. A page whose field would be under it slides up until the field is clear, and back. It covers the bottom of the window: `style.KeyboardHeight()` in Go and `env(keyboard-inset-height)` in CSS are how much. It holds the home bar's height too, so what stands at the bottom takes the larger of it and `style.SafeBottom()`. Text an input method composes, Japanese for one, comes once it is finished.

The errors ember prints are kept in `errors.log`, and a crash in `crash.log`, both in the app's `Library/Application Support`. On a simulator, `xcrun simctl get_app_container booted dev.ember.controls data` says where that is.

The workflow "iOS" (`.github/workflows/ios.yml`), started by hand on GitHub, runs `17-controls` in a simulator and works it as a finger does; its pictures are the run's artifact.

[ember on a phone](../03-windows/08-on-a-phone.md) says what is proven and what is not.

## Run in the browser

The guide's windowed examples also run in the page, built for WebAssembly and drawn with WebGPU. When a page can't run them, it shows the screenshot and says why.

The browser needs two things:

- **WebGPU.** Recent desktop Chrome, Edge, Safari and Firefox have it.
- **A secure page.** Browsers give WebGPU only to pages over https or from localhost. A guide served over http from a network address, such as a phone reaching `http://192.168.…`, has none.

### Turn WebGPU on

| Browser | WebGPU |
|---|---|
| Chrome, Edge | On by default on Windows, macOS, ChromeOS and Android. On Linux, turn on `chrome://flags/#enable-unsafe-webgpu` and restart. |
| Safari | On by default from Safari 26. Before that: Settings › Advanced › "Show features for web developers", then Develop › Feature Flags › WebGPU. |
| Firefox | On by default on Windows and macOS in recent versions. Elsewhere, set `dom.webgpu.enabled` to true in `about:config` and restart. |

WebGPU is also off when the browser blocks the graphics driver, or when hardware acceleration is off (Chrome and Edge: Settings › System). Update the driver or turn acceleration back on. [webgpureport.org](https://webgpureport.org) shows what your browser offers.

### Build an example for the browser

`task web PKG=./examples/23-sprites` builds one into `dist/web`, with its page. Serve that folder from localhost and open it:

```sh
python3 -m http.server -d dist/web
```
