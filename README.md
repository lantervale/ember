<div align="center">

# ember

**A 2D game engine in plain Go. WebGPU on the desktop and in the browser.**

[![CI](https://github.com/lantervale/ember/actions/workflows/ci.yml/badge.svg)](https://github.com/lantervale/ember/actions/workflows/ci.yml)
[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![MIT](https://img.shields.io/badge/licence-MIT-green)](LICENSE)
[![Guide](https://img.shields.io/badge/guide-lantervale.github.io%2Fember-orange)](https://lantervale.github.io/ember/)

<img src=".github/readme/horde.png" width="560" alt="A horde closing in on the hero at a crypt door, lit by torches, in Lantervale">

<sub>**Lantervale**, our game in development, made with ember.</sub>

</div>

## Highlights

- 🧱 **Plain Go ECS**: entities are structs, systems are small objects. No codegen, no editor.
- 🔥 **WebGPU renderer**: Metal, Vulkan, Direct3D 12, and the browser with the same code.
- 💡 **2D lights**: point, cone, directional and shape lights, soft shadows.
- ✨ **Effects**: particles, WGSL shaders, blend modes, render textures.
- 🗺️ **Worlds**: sprites, animations, tile maps, Tiled levels, collision, pathfinding.
- 🖼️ **UI in HTML + CSS**: flex, grid, the cascade, checked pixel for pixel against Chrome.
- 🔤 **Text**: font files, bitmap fonts, colour emoji, `:shortcodes:`.
- 🎮 **Input and sound**: keyboard, mouse, gamepads, touch, gestures; music, positional sound, reverb.
- 🧪 **Headless tests**: no GPU, no real time, every UI element reachable by path.

## Samples from the guide

Each one is an example of [the guide](https://lantervale.github.io/ember/): click it for its page, its code and a live version in the browser.

<table>
<tr>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/2d/lights/point-lights/"><img src=".github/readme/point-lights.gif" alt="A torch casting soft shadows from trees and pillars"></a></td>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/2d/lights/cone-lights/"><img src=".github/readme/cone-light.gif" alt="A flashlight cone aimed at the mouse"></a></td>
</tr>
<tr>
<td align="center"><a href="https://lantervale.github.io/ember/docs/2d/lights/point-lights/">Point lights</a></td>
<td align="center"><a href="https://lantervale.github.io/ember/docs/2d/lights/cone-lights/">Cone lights</a></td>
</tr>
<tr>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/2d/particles/"><img src=".github/readme/particles.gif" alt="A campfire of flames, sparks and smoke"></a></td>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/2d/2d-shader/"><img src=".github/readme/shader.gif" alt="Ripples from a WGSL shader where the mouse clicks"></a></td>
</tr>
<tr>
<td align="center"><a href="https://lantervale.github.io/ember/docs/2d/particles/">Particles</a></td>
<td align="center"><a href="https://lantervale.github.io/ember/docs/2d/2d-shader/">A 2D shader</a></td>
</tr>
<tr>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/ui/walkthroughs/controls/"><img src=".github/readme/ui-controls.gif" alt="A settings panel: text input, slider, progress bar, checkboxes"></a></td>
<td width="50%"><a href="https://lantervale.github.io/ember/docs/text/emoji/"><img src=".github/readme/emoji.png" alt="Monochrome and colour emoji in text and a chat input"></a></td>
</tr>
<tr>
<td align="center"><a href="https://lantervale.github.io/ember/docs/ui/walkthroughs/controls/">UI controls</a></td>
<td align="center"><a href="https://lantervale.github.io/ember/docs/text/emoji/">Emoji</a></td>
</tr>
<tr>
<td colspan="2" align="center"><b><a href="https://lantervale.github.io/ember/docs/">More in the guide →</a></b></td>
</tr>
</table>

## Games

<table>
<tr>
<td width="50%"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-tetris.wasm.gz"><img src=".github/readme/tetris.png" alt="Tetris made with ember"></a></td>
<td width="50%"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-2048.wasm.gz"><img src=".github/readme/2048.png" alt="2048 made with ember"></a></td>
</tr>
<tr>
<td align="center"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-tetris.wasm.gz">Play Tetris</a> · <a href="games/tetris">code</a></td>
<td align="center"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-2048.wasm.gz">Play 2048</a> · <a href="games/2048">code</a></td>
</tr>
<tr>
<td width="50%"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-snake.wasm.gz"><img src=".github/readme/snake.png" alt="Snake made with ember"></a></td>
<td width="50%"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-flap.wasm.gz"><img src=".github/readme/flap.png" alt="Flap made with ember"></a></td>
</tr>
<tr>
<td align="center"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-snake.wasm.gz">Play Snake</a> · <a href="games/snake">code</a></td>
<td align="center"><a href="https://lantervale.github.io/ember/live/index.html?wasm=games-flap.wasm.gz">Play Flap</a> · <a href="games/flap">code</a></td>
</tr>
</table>

## Made with ember

<table>
<tr>
<td width="50%"><img src=".github/readme/sanctuary.png" alt="Lantervale's sanctuary lit by torches and candles"></td>
<td width="50%"><img src=".github/readme/power-ups.png" alt="Lantervale's power-up cards over the paused game"></td>
</tr>
<tr>
<td align="center"><sub>Lantervale: a room lit by its torches</sub></td>
<td align="center"><sub>Lantervale: a power-up screen</sub></td>
</tr>
</table>

## Quick start

Needs Go 1.27, [Task](https://taskfile.dev) (`brew install go-task`) and a [WebGPU-capable GPU](docs/01-getting-started/README.md).

```sh
git clone https://github.com/lantervale/ember
cd ember
task wgpu                        # the WebGPU library
go run ./examples/01-hello-cube
```

## Hello

In an empty folder, with Go 1.27 and a C compiler:

```sh
mkdir hello
cd hello
go mod init example.com/hello
GOPROXY=direct go get github.com/lantervale/ember@main
```

Save this as `main.go`:

```go
package main

import (
	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
)

func main() {
	ember.New().
		AddEntities(platform.NewWindow(platform.Title("hello"), platform.Size(640, 360)).
			Add(twod.NewText("Hello, ember", twod.At(320, 180), twod.FontSize(32)))).
		MustRun()
}
```

Then fetch the WebGPU library, once, and run it:

```sh
go mod tidy
go run github.com/lantervale/ember/tools/wgpu
go run .
```

<img src=".github/readme/hello.png" width="480" alt="A window titled hello showing Hello, ember">

The guide shows ember's `main`: the last release, v0.2.10, holds `ember/kit` and `ember/html` but not what `main` has added since, so take `main` with `@main`, with `GOPROXY=direct` (in PowerShell, `$env:GOPROXY = "direct"` first): Go's module proxy can lag `main` by an hour, and the guide then names things your copy does not have (`undefined: ui.OnPointerCancel` is one). [A first screen](docs/01-getting-started/02-first-screen.md) goes on from here with the kit and styles written in Go, a test and a picture.

## ember without CSS

The interface engine, `ui`, no longer imports the CSS language since 25 December ([ember#1248](https://github.com/lantervale/ember/pull/1248)): a program that writes its elements and its styles in Go, such as `examples/95-selectors`, links no CSS parser. A program that reads CSS text imports `css`: `css.Style`, `css.CSS`, `css.Stylesheet`, `css.AddSheet` and the rest take the text. A program gives its Documents their look with `ui.Defaults(html.Defaults(), kit.Base(), html.Controls())` ([decision 0305](docs/99-decisions/0305-a-program-gives-its-documents-their-default-look.md)), its own sheets written in Go with `ui.Styles` and a font with `ui.FontFace` ([decision 0307](docs/99-decisions/0307-a-programs-own-look-and-fonts-are-given-in-go.md)). The plan, [ember#867](https://github.com/lantervale/ember/issues/867), goes on: `ui` gives a Document no look but its program's; the language's files moved from `ui/css` to `css` on 26 December ([ember#1329](https://github.com/lantervale/ember/pull/1329)), and the kit's 126 rules written as text are Go rules since 26 December ([ember#1327](https://github.com/lantervale/ember/pull/1327)), its own styles and its `ColorRect`, `Glow` and `Columns` are values too ([ember#1346](https://github.com/lantervale/ember/pull/1346)), so that the kit links no CSS parser; the element names moved from `ui` to `html` on 26 December ([ember#1354](https://github.com/lantervale/ember/pull/1354)). [The packages of ui](docs/05-ui/11-packages.md) marks every box.

![ember's packages today, and after the interface engine stops depending on CSS](docs/design/ember-without-css.svg)

## Learn

- 📖 [The guide](https://lantervale.github.io/ember/): one idea per page, its examples runnable in the page (`task docs` serves it locally)
- 🧩 [Tons of examples](examples), written by AI and carefully reviewed by humans: `go run ./examples/NN-name`
- 🧭 [Design decisions](docs/99-decisions/README.md): each choice and the alternatives it beat

> ember is young: its API still moves, and the guide shows only what is ready.

## Licence

Code under [MIT](LICENSE). Pictures, fonts and sounds: see [CREDITS.md](CREDITS.md).
