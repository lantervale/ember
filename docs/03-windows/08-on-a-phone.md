# ember on a phone

A program made with ember builds as an iOS app and runs in the iOS simulator. This page says what is proven, what is not, and how a program is written for a screen with a finger on it. Android is a plan and nothing more.

## What is proven

- **In the simulator.** `examples/17-controls`, built as an iOS app, ran on an iPhone 17 with iOS 26.5 on GitHub's macOS machine, drawn on Metal ([the latest run](https://github.com/lantervale/ember/actions/runs/52045677164)). The example fills the screen, clear of the notch and the home bar; a finger throws a list to its end; the phone's keyboard comes up and types. An earlier run had three taps from Apple's UI test tool move the slider, tick a box and open the save slots ([that run](https://github.com/lantervale/ember/actions/runs/52031886800)). A workflow named "iOS", started by hand, makes `17-controls` an app, starts it in an iPhone's simulator and works it as a finger does: the slider, a check, the panel, a throw of the list, the keyboard, each step changing its own part of the screen, its pictures kept as the run's artifact (ember#1512). The keyboard's height and a field sliding clear of it were seen in a later run, 52051390646, which GitHub marks failed for a check of a temporary branch of the author's, not for the app (ember#1519, #1522).
- **Drawing on demand.** A program with `FramesOnDemand` works on iOS, and was seen in the simulator ([run 52063880338](https://github.com/lantervale/ember/actions/runs/52063880338)): an app at rest draws almost no frame (159 frames in 67 s in that run), wakes at a touch, takes typing, and still answers after a trip to the home screen (ember#1527). What it saves of a battery is not measured.
- **The user's settings.** A program knows dark mode, less motion, more contrast and the preferred languages, as on the Mac and the web, through `platform.Preferences`, so rules written for them (`prefers-color-scheme` and the others) apply on a phone. In the simulator ([run 52069327644](https://github.com/lantervale/ember/actions/runs/52069327644)) the program logged what it was told: light, then dark, then more contrast, then less motion, each changed from outside while it ran, and all three kept at the next launch; the language was en-US. A change of language while the program runs was not tried (ember#1583).
- **2D lights.** A game lit by 2D lights draws in the iPhone's simulator: the renderer asks the device how long a uniform buffer it binds and draws as many lights as fit, 128 at the simulator's 16 KB, 256 where there is room as on a desktop, and a program with more is told once ([run 52066544547](https://github.com/lantervale/ember/actions/runs/52066544547); ember#1572). What a real phone allows is not measured.
- **The build.** On a Mac with Xcode, the app builds, links and is signed ad hoc, for the simulator and for a phone.
- **The plain Go.** The fingers, a finger scrolling and throwing, the notch's insets and a page at an iPhone's size are tested on a desktop, with no phone.

## What is not proven

- **A real phone.** Nothing has run on one: a phone takes an app signed with an Apple account.
- **A swipe to another app.** The fix, that the touch the system takes back clicks nothing, is written and tested on a desktop; it was not seen in the simulator.
- **A keyboard plugged into the phone.** It is tested in Go only, never in the simulator.
- **The logs on iOS.** An app keeps its errors and its last crash in its own files (below); what the simulator showed of that folder was not seen yet.
- **A change that breaks the iOS app.** A pull request's CI has no Mac, so it does not build the app: a change to `platform.Backend` can break it unseen until the workflow run by hand.

## What is not there

- The system's corrections and capitals on the keyboard.
- Text being composed, in the languages that compose it.
- Hovering and a right button, which a finger has no gesture for.

## The keyboard and the logs

The phone's keyboard comes up while a text field has the caret, and goes with it. What it types, its erase and its return reach the window's input as on a desktop; a plugged-in keyboard gives its keys too, held and repeated (ember#1512). Japanese and the other languages that compose come once the word is finished: composing is not there.

A page can stand on the keyboard: `style.KeyboardHeight()` in Go and `env(keyboard-inset-height)` in CSS are its whole height from the window's bottom edge, the home bar's included, and 0 with no keyboard and on a desktop; a program reads it as `win.SafeArea().Keyboard` (ember#1519). A keyboard that floats or is split, on an iPad, counts for 0. A page that does not stand on it does not need to: a page whose text field is under the keyboard slides up until the field is clear, and back when the keyboard goes; only the drawing moves, and `BoxOf` answers in the window's points, the slide counted (ember#1522).

An app keeps the errors ember prints in `errors.log` and a crash in `crash.log`, in its own `Library/Application Support`, and the crash of the run before in `crash.last.log`; `EMBER_CRASH_DIR` names another folder, as on a desktop. An empty `crash.log` stays after a good run, since iOS ends an app without a word. A Document's warnings (`doc.Warnings()`) are printed on iOS too, and show while the error log is open (ember#1514). `crash.log` holds what the Go runtime says, without the machine's description a desktop's has.

## Build and run

On a Mac with Xcode and an iOS simulator, one command in ember's clone builds a program, starts it in the simulator and shows what it prints until Ctrl-C:

```sh
task run:ios PKG=./examples/17-controls WINDOW=1
```

It takes the simulator that runs; with none, it starts the first iPhone of the newest iOS. Without `WINDOW=1` no window opens, and a simulator it started is shut down with the program. A Mac that lacks Xcode or a simulator is told what to install.

`task package:ios PKG=./examples/17-controls NAME=controls` makes the app alone, in `dist/controls-ios-simulator`. `DEVICE=phone` makes it for a phone: `SIGN_AS` names the certificate and `PROFILE` the provisioning profile's file. The packaging script fetches the WebGPU library for the simulator or the phone when it is not there, and the app carries it in its `Frameworks` ([where a game finds the library](../01-getting-started/README.md#where-a-game-finds-the-library)).

## What a program sees

A program's `main` is the same as on a desktop: `ember.New()` takes the phone's platform from `GOOS` ([decision 0313](../99-decisions/0313-on-a-phone-a-program-is-one-view-and-the-first-finger-its-pointer.md)).

- **One view.** The primary window is the whole screen, whatever size the program asked for.
- **Fingers.** Every finger is a touch, in window points (`input.Touchscreen`; [Touch](../08-input/06-touch.md)). The first finger down is also the pointer, with its left button, so what works with one mouse button works at once; when it lifts, nothing stays hovered. A finger that moves scrolls what is under it and throws it ([a finger on a page](../08-input/06-touch.md#a-finger-on-a-page)).
- **The background.** The World stands still, and time does not pass for it.
- **The notch and the home bar.** `win.SafeArea()` says how many points of each edge the phone covers (all zero on a desktop), and `env(safe-area-inset-top)` and the three others read it in a sheet, following the phone when it is turned.
- **No mouse.** A page answers `pointer: coarse` and `hover: none` from its first frame.

## Writing for a phone

A sheet in Go asks whether there is a mouse and keeps clear of what the phone covers:

```go
style.Rule(
	selector.ID("menu"),
	style.PaddingTop(style.SafeTop()),
	style.PaddingBottom(style.SafeBottom()),
).When(media.Not(media.CanHover()))
```

`media.CoarsePointer()` asks whether the pointer is a finger. `17-controls` fills a phone's screen this way ([phone.go](../../examples/17-controls/phone.go)); in CSS the same are `@media (any-hover: none)` and `env(safe-area-inset-top)`. A `kit.Window` in another program still shows its title bar on a phone.

## Android

Only a plan: every package of ember without cgo builds with `GOOS=android GOARCH=arm64`, and the wgpu-native release ember pins has libraries for Android. A `NativeActivity` platform, the build as a shared library and the packaging are not written, and the tools they need are not installed on the machines here.
