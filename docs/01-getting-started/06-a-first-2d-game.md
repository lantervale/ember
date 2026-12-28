# A first 2D game

A small 2D game from an empty folder: a hero who walks with the keys or a pad in a level drawn in Tiled, stopped by its walls, carrying a light that casts shadows; he picks up coins with a sound; Escape or Start opens a pause menu from the kit. It is 364 lines of Go with its tests, it runs in a window, as a macOS app and in the browser, and every piece of it is on a page of the guide that goes further.

![The hero, a little way into the level, with his light on the walls and a coin ahead](first-2d-game.png "ember · a first 2D game")

## Start the folder

Make the module as [A first screen](02-first-screen.md) does, with the library fetched once:

```sh
mkdir lantern
cd lantern
go mod init example.com/lantern
GOPROXY=direct go get github.com/lantervale/ember@main
go run github.com/lantervale/ember/tools/wgpu
```

In PowerShell, set `$env:GOPROXY = "direct"` first, and then `go get github.com/lantervale/ember@main`.

The game is the example `63-first-2d-game`: copy its Go files and its `data` folder into yours, and `go run .` runs it. The files are the rest of this page, one by one.

## The art is made for it

`data` holds the pictures, the level and the sound: `hero.png`, a strip of 16 by 16 frames; `tiles.png` and `tiles.tsj`, a tileset of 16 by 16 tiles; `level.tmj`, a level drawn in [Tiled](../06-2d/11-tiled.md); and `coin.wav`. They were made for this example, from formulas, with no pixel or sound from any bought pack, and they go with ember under its licence, so you may copy them to begin with and replace them with your own.

## A window and a main

`main` builds the game and runs its World; a game is a `world.World` with entities (the window, the sprites, the camera) and systems, small objects with an `Update`.

[main.go](../../examples/63-first-2d-game/main.go)

## Keys and a pad

An action is what the player means, whatever button says it. `input.Bind` gives each one its keys and its pad buttons, and the game reads `Left`, `Right` and the others, never a key: one set of bindings serves the keyboard and a pad ([Actions](../08-input/04-actions.md), [Gamepads](../08-input/05-gamepads.md)).

[controls.go](../../examples/63-first-2d-game/controls.go)

## The game

[game.go](../../examples/63-first-2d-game/game.go)

`newGame` does everything, in the order of the pieces below.

- **A sprite.** `twod.LoadTexture` reads `hero.png`, `twod.Strip` cuts its frames, and `twod.NewSprite` with `Animate` walks through them: `Play("walk")` while he moves, `Stop()` when he does not ([Sprites](../06-2d/01-sprites.md), [Sprite sheets](../06-2d/02-sprite-sheets.md)).
- **A level from Tiled.** `twod.LoadTiled` reads `level.tmj`; `twod.PixelScale(2)` draws it twice as large, so a 16-pixel tile is 32 points. A level has layers: a tile layer becomes a `TileMap` in a layer of the window, and an object layer gives the places things start at, here a `start` and the `coin`s. **An object's `Rect` is in the map's pixels, not the level's points**, so the game asks `level.RectOf(o)`, the object's box in points, and puts the hero at its `Center()`; a sprite made with `level.Sprite(o)` is already scaled. A game that read `o.Rect` straight would look right at half the way, inside the level, and only a test would show it ([Tiled maps](../06-2d/11-tiled.md)).
- **Walls.** `collide.NewSpace()` holds what stops what: `AddSolid(tiles.Of(layer.TileMap()))` makes the walls of the tile layer solid, and the hero gets a `collide.NewBody(collide.Box(16, 16))`. Then `Move` walks the hero by a step and stops him at a wall. **`AddSystems(collide.NewTracker(space))` is what makes the walls stop him**: without the tracker the space does not know his body and he walks through every wall. `Move` says so once in the log: `collide: Move goes through walls: the space does not know the bodies. Add its tracker to the World: AddSystems(collide.NewTracker(space))` ([Collision](../06-2d/09-collision.md)).
- **A light.** The two layers are `light.Lit()`, the camera has `light.Ambient` for the dark and `light.OccludersFrom(space)` so the walls cast shadows, and the hero carries a `light.NewPoint` ([Lit layers and ambient](../06-2d/19-lights/01-lit-layers.md), [Shadows](../06-2d/19-lights/03-shadows.md)).
- **A camera.** `twod.Follow(hero)` keeps him in view and `twod.Bounds(level.Bounds())` keeps the view inside the level, whose edges in points the level gives ([A 2D camera](../06-2d/05-a-2d-camera.md)). Without a camera the level is drawn from its corner.
- **A sound.** The game imports `audio/wav` for its decoder: without that import, `audio.Load` fails, and says which one to add: `audio: unknown format: import its decoder, _ "github.com/lantervale/ember/audio/wav"`. `audio.NewMixer()` is added to the World beside the window, and `mixer.Play(clip)` plays the coin's sound when one is taken. **Without the mixer in the World there is no sound**: `Play` returns a voice as usual, and a sound played a second or more after the first logs once, `audio: no sound: the mixer is in no World. Add it beside the window: AddEntities(mixer)` ([Play a sound](../09-audio/01-play-a-sound.md)).

## A pause menu from the kit

![The game paused: a panel with Paused, Resume and Quit over the level](first-2d-game-pause.png "ember · a pause menu")

The menu is a `ui.Document` from the kit, added to the window and hidden until it is needed. Pausing is three things: show the menu, stop the clock (`Time().Scale = 0`, so nothing moves, the hero included), and give the focus to the Resume button, so that Enter presses it. `ui.OnBack` on the panel closes it, which Escape sends. **A pad's Start is no Back**, so the game closes the menu on it itself: the `pause` system in the file below opens and closes it on the `Pause` action, which Escape and Start both bind ([Time](../02-world/07-time.md), [Focus and keys](../05-ui/05-focus-and-keys.md), [Kit](../05-ui/07-kit/README.md)).

[pause.go](../../examples/63-first-2d-game/pause.go)

## Test it

Four tests, with no window and no real time: a second of play takes the first coin and its sound is heard (`audio.NewRecorder` records what the mixer plays); a wall stops him; a pad walks him and its Start pauses and resumes; Escape opens the menu, closes it, and Enter on Resume closes it. `RunFrames` runs the frames, and `SetKey` and the pad's calls play the player.

[game_test.go](../../examples/63-first-2d-game/game_test.go)

## Ship it

In the folder of the game:

```sh
go run github.com/lantervale/ember/tools/package
go run github.com/lantervale/ember/tools/package -web
```

The first makes a macOS app of it and the second a page for the browser, with no option, and both play as the window does ([Ship your program](04-ship-your-program.md)). In the browser, quitting shows "The game has ended" and "Play again". `-web` prints the command that serves the page, with the first port from 8000 up that nothing on your machine answers.

## Try it

[63-first-2d-game](../../examples/63-first-2d-game)

```sh
go run ./examples/63-first-2d-game
```
