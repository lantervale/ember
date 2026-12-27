# Ship your program

A program of your own, built from an empty folder, becomes a macOS app that opens with a double click, or a page for the browser: one command, and the app holds the graphics library it needs. This page says what the command does, what is in the app, how it is signed today, and what does not exist yet.

## From an empty folder

In the folder of [a first screen](02-first-screen.md), or of any program that imports ember, on a Mac with Go and Xcode's command line tools:

```sh
go run github.com/lantervale/ember/tools/package
```

It builds the program, fetches the WebGPU library the first time (into your own caches, as `go run github.com/lantervale/ember/tools/wgpu` does), and writes the app:

```
building hello…
hello is ready:
	open "dist/hello-darwin-arm64/hello.app"
```

`open` starts it, and a double click does too. A program that does not build leaves the last app whole: the new one is made beside it and takes its place at the end.

## What the app holds

`dist/<name>-darwin-<arch>/<name>.app` holds, from a run on an Apple-silicon Mac of a program named `hello`:

```
hello.app/Contents/Info.plist
hello.app/Contents/MacOS/hello
hello.app/Contents/Frameworks/libwgpu_native.dylib
hello.app/Contents/Resources/LICENSE-wgpu-native.APACHE
hello.app/Contents/Resources/LICENSE-wgpu-native.MIT
hello.app/Contents/_CodeSignature/CodeResources
```

- `MacOS/hello` is the program, 8 MB for the README's Hello.
- `Frameworks/libwgpu_native.dylib` is wgpu-native, the library the program loads when it starts, 6.9 MB. The program finds it there ([where a game finds the library](README.md#where-a-game-finds-the-library)), so the app runs on a Mac that never ran `tools/wgpu`. Its two licences are in `Resources`.
- `Info.plist` holds the app's name, identifier and version, and `LSMinimumSystemVersion` of **11.0**: the oldest macOS it runs on. The command refuses a program or a library that asks for a later one.
- `_CodeSignature` is the ad hoc signature below: `codesign --verify --strict` accepts the app.

## What you can say

The options go before a folder, which names a main package elsewhere (`./cmd/notes`); without one it is the folder you are in.

| Option | What it sets | Without it |
|---|---|---|
| `-name` | the app's name | the program's folder |
| `-id` | its identifier, such as `com.example.notes` | `dev.ember.<name>` |
| `-version` | its version, such as `1.2.0` | `0.0.0` |
| `-arch` | `arm64` or `amd64`, for an Intel Mac | this Mac's |
| `-into` | the folder it is written in | `dist` |

## For the browser

On any system, the same command with `-web` makes a page for the browser instead of an app:

```sh
go run github.com/lantervale/ember/tools/package -web
```

```
building hello for the browser…
hello is ready: dist/hello-web
Put the folder on a web server, over https. To try it here:
	python3 -m http.server -d "dist/hello-web" 8000
then open http://localhost:8000
```

The port is the first from 8000 on that nothing on your machine answers. Give Python one yourself if you start it later: it starts on a taken port with no error, and the browser then shows the other program.

`dist/<name>-web` holds `index.html` with the program's name as its title, `main.wasm` (the program built for WebAssembly), `fs.js`, and `wasm_exec.js` from your own Go, so the two always agree. For the README's Hello, `main.wasm` is 11 MB, and 3 MB compressed with `gzip`; the page can read a `.wasm.gz`, but the command does not write one, so put the folder on a server that compresses what it sends. A browser gives WebGPU only to a page served over https or from localhost ([Run in the browser](README.md#run-in-the-browser)). `-id`, `-version` and `-arch` are an app's: with `-web` they are refused.

## Signing, as it is today

The app is signed for the machine that made it, ad hoc: it runs there. A copy downloaded to another Mac shows macOS's warning about an unidentified developer. Opening it without a warning takes an Apple Developer ID and Apple's notarization, which the command does not do, and nothing in ember does. The app has no icon of its own either.

## What does not exist yet

- **Windows and Linux apps, from a program of your own.** An app is made on a Mac only; on another system the command says so, tells you `-web` makes a page anywhere, and names what to give beside the program: the library, which `go run github.com/lantervale/ember/tools/wgpu` fetches. Windows and Linux builds of a game exist inside ember's own clone, with `task package` ([Ship a game](README.md#ship-a-game)).
- **An iOS app of your own.** `task run:ios` and `task package:ios` are the clone's too ([ember on a phone](../03-windows/08-on-a-phone.md)).
- **An icon, a Developer ID and notarization** for the Mac app.
