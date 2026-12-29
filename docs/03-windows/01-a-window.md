# A window

One window and what it can do: a title, a size and a background, size limits, fullscreen, its own title bar, and what it shows. A label in its corner shows the window's size, and the ground is seen through an orbit camera.

![The window, with its size in the corner](window.png "ember · window")

## The window

A window is an entity: `platform.NewWindow` makes it from its options, and adding it to the World opens it.

- `MinSize(320, 180)` stops it from being resized smaller.
- `AspectRatio(16, 9)` keeps its shape while resizing.
- Its children show in it: the label, a `kit.Label` in a small ui Document padded 16 points from the corner by its sheet; the ground; and `camera.NewOrbit`, which turns around the ground as you drag the mouse in the window.

[main.go](../../examples/09-window/main.go)

### Vsync

A window presents its frames in step with the display's refresh, unless it's given `platform.VSync(false)`. Then frames run as fast as they come, which suits measuring. The window still shows at most one frame each refresh and draws the others without showing them, so the window system never stalls the game.

### When the GPU falls behind

At most three frames are with the GPU at once: the one it draws, one ready for it, and the one being made. Where it draws each within a few milliseconds, up to twelve are, as a wait for one would take longer than the frame. A program that makes them faster than they are drawn waits, so that they don't pile up with all they hold. `EMBER_STATS=1` shows it as `wait for the GPU`.

### Frames on demand

A game moves every frame; a page mostly doesn't. A window given `platform.FramesOnDemand()` has the loop sleep between frames once every open window draws on demand: nothing ticks, draws or presents until an input event comes, or until something asks for a frame. Whatever changes the window's content off the frame asks for one itself, from any goroutine: `win.RequestFrame()` for a frame as soon as the loop can run one, `win.RequestFrameAt(t)` for one at a time, a caret's next blink. A Document asks for its own frames: its animations, its blinking caret, its pictures landing. A frame that runs for a pointer move and finds every Document drawing what it drew the frame before uploads and presents nothing: the window keeps showing its last frame. An event the World emits asks for the frame that reads it. On macOS, what the system hands the program between frames wakes the loop too: a menu, tray or Dock item chosen, a file dialog answered, a notification clicked, files or links opened. A hidden run (`EMBER_HIDDEN_FPS`) keeps its pace as a floor: a frame asked for comes no sooner than the pace since the one before. On iOS the app looks at each refresh of the screen whether a frame is wanted, and runs none when it is not. `EMBER_TRACE_WAKES=1` prints what asked for each frame of a window on demand: an event, a request, input, a time asked for. A frame nobody asked for never comes, so a program that counts on a tick every frame leaves the option off (decision [0287](../99-decisions/0287-a-window-on-demand-sleeps-until-something-asks-for-a-frame.md)).

## Something to see

The ground is a prop: a transform and a model.

[ground.go](../../examples/09-window/ground.go)

## Reading the window's size

`ShowSize` holds the window and its label, reads the window's size and sets the label's text every frame.

[size.go](../../examples/09-window/size.go)

## Fullscreen

Every option has a setter for while the game runs. `ToggleFullscreen` reads the window's own input and switches fullscreen with `SetFullscreen` when F is pressed.

[fullscreen.go](../../examples/09-window/fullscreen.go)

## Drawing your own title bar

A program that draws its own header, as a browser draws its tabs, gives its window `platform.OwnTitleBar()`. The content fills the title bar and the title is hidden, while the window keeps the system's buttons, edges, shadow and corners ([decision 0091](../99-decisions/0091-a-window-keeps-the-systems-frame-under-its-own-title-bar.md)).

```go
win := platform.NewWindow(platform.Title("explorer"), platform.OwnTitleBar())

area := win.TitleBarArea() // read each frame: zero in fullscreen
css.SetStyle(header, fmt.Sprintf("height: %gpx; padding-left: %gpx", area.Height, area.Left)) // 40 and 84 on macOS 26
```

| Method | What it does |
|---|---|
| `win.TitleBarArea()` | What the system still draws over the content, in points: the bar's `Height`, and the widths its buttons take at the `Left` and the `Right`. Zero when nothing lies over the content. |
| `win.StartDrag()` | The system moves the window with the pointer, from the left press being handled to its release. The window's input reads the button as up from then. |
| `win.DoubleClickTitleBar()` | What the system does for a double click on a title bar: on macOS zoom, minimise or nothing, as the user set it. |

A ui screen calls neither method: it marks its header `app-region: drag` in its sheet ([CSS](../05-ui/03-css.md)). A press on the header's empty part then drags the window and a double click zooms it, while its buttons and tabs still click.

Only macOS does this. Windows and Linux keep their title bar above the content, and a page in a browser has none: there the area is zero and the two methods do nothing, so the same header works everywhere without a branch. A hidden run reports zero too; a test sets an area with `win.SyncTitleBar(area)`. [light](https://github.com/lantervale/light), a small web browser built on ember, draws its tabs this way.

## Keeping the display awake

A game played with a gamepad touches neither keyboard nor mouse, so the display would dim and sleep in the middle of play. A `platform.KeepAwake` keeps it on while it is in the World, held, and the program has a window:

```go
awake := platform.NewKeepAwake("Playing")
w.AddEntity(awake)

awake.SetHeld(false) // the menu: the display may sleep again
```

The reason is what the system shows a user who asks why the display stays on (`pmset -g assertions` on macOS). Letting it go, removing it, closing the last window and the program ending each give the display back. Only macOS keeps it awake for now; elsewhere, and in a test, a hidden run or a capture, a `KeepAwake` changes nothing ([decision 0274](../99-decisions/0274-a-program-keeps-the-display-awake-while-it-holds-a-request.md)).

## When it fails

If the window can't open, or a panic escapes a frame, ember writes a `crash.log`. A player who reports a crash or a wrong picture sends it, with the `errors.log` beside it.

### What the log holds

- the reason, and the panic's stack;
- the Go, GLFW and wgpu-native versions;
- a "Graphics:" line with the backend (Metal, Direct3D 12, Vulkan or OpenGL), and the graphics card;
- the error lines the engine printed before the crash.

`errors.log`, when there is one, holds the error lines the engine printed during that run, such as a shader the graphics card refused.

Two failures get a reason written for players:

- no graphics adapter WebGPU can draw with: "Ember found no graphics adapter to draw with", naming what it tried, with advice on drivers, Remote Desktop and virtual machines;
- no WebGPU library: "ember found no graphics library, wgpu-native, to draw with", then the command that fetches it for a program being written, and for a game given to a player, that installing it again puts it back.

### Where it goes

The log lands in the player's config folder, under the primary window's title made into a name. For a window titled "Ember Quest":

| System | Path |
|---|---|
| macOS | `~/Library/Application Support/ember-quest/crash.log` |
| Windows | `%AppData%\ember-quest\crash.log`; a message box also gives the reason and the log's path, so a game built without a console never fails in silence |
| Linux | `$XDG_CONFIG_HOME/ember-quest/crash.log`, or `~/.config/ember-quest/crash.log` without it; the reason is also printed to the terminal that started the game |

With no config folder, it goes to the temporary folder. `ember.CrashLog(path)` writes it elsewhere. A program that can be told where to keep its data gives a path in that folder, so that a second copy leaves the first one's log alone.

### What a clean run leaves

Nothing. The log's folder is made as the game starts, since the log must be open before a crash can be written into it. A clean exit removes that folder when the run made it and nothing is in it. A folder that was there before, or that holds any file (an `errors.log`, an earlier crash's log, the game's own saves), is never touched.

A run killed from outside has no clean exit: it leaves the folder with an empty `crash.log`. If the game had crashed before, that earlier crash's log is beside it as `crash.log.last`, and that is the file a player sends. It stays there however many runs are killed after it, and the next clean exit makes it `crash.log` again.

### In tests and captures

A hidden run (`EMBER_HIDDEN=1`) never writes in the player's config folder, even when `ember.CrashLog` names a path in it. Its log goes to a temporary folder of its own, and a run that fails prints where.

A test or a capture chooses the folder with `EMBER_CRASH_DIR=dir`: `dir` stands in for the config folder, so the log lands in `dir/ember-quest/crash.log`. It wins over a path given to `ember.CrashLog`: whoever starts the program chooses, not the program. `golden.Run` sets it for each scene, to `crash` in the scene's test folder, unless the scene's own `Env` names another.

## Settings a run reads

A program run on the desktop reads these variables from its environment, for tests, captures and finding out what a frame does:

| Variable | What it does |
|---|---|
| `EMBER_HIDDEN=1` | Opens the windows invisible and plays no sound. macOS is asked not to slow the run, as it does a program nobody sees. |
| `EMBER_SCALE=2` | In a hidden run, the pixels a point the windows draw at, whatever the screen's. |
| `EMBER_HIDDEN_FPS=120` | In a hidden run, the most frames a second; without it a hidden run waits for the GPU alone. |
| `EMBER_FRAMES=n` | Quits after `n` frames, drawing every frame to reach them, in a window on demand too. |
| `EMBER_CRASH_DIR=dir` | The folder the crash and error logs go under, in place of the user's config folder and of `ember.CrashLog`'s path. |
| `EMBER_STATS=1` | Prints, on quitting, the GPU, the frame, tick and render times, each system and the GPU's passes. |
| `EMBER_CPUPROFILE=file` | Writes a CPU profile of the frames after a warm-up of 60. |
| `EMBER_TRACE_INPUT=1` | Prints every key event the windows receive. |
| `EMBER_TRACE_WAKES=1` | Prints what asked for each frame of a window drawing on demand. |
| `EMBER_TRACE_KEYS=1` | Prints each stage a key goes through, to the millisecond. |

The `EMBER_CAPTURE` variables, which take the guide's pictures, are listed in the documentation of `platform/desktop`.

## Try it

[09-window](../../examples/09-window)
