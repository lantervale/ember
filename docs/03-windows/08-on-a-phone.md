# ember on a phone

A program made with ember builds as an iOS app and runs in the iOS simulator. This page says what is proven, what is not, and how a program is written for a screen with a finger on it. Android is a plan and nothing more.

## What is proven

- **In the simulator.** `examples/17-controls`, built as an iOS app, ran on an iPhone 17 with iOS 26.5 on GitHub's macOS machine, drawn on Metal ([the latest run](https://github.com/lantervale/ember/actions/runs/52045677164)). The example fills the screen, clear of the notch and the home bar; a finger throws a list to its end; the phone's keyboard comes up and types. An earlier run had three taps from Apple's UI test tool move the slider, tick a box and open the save slots ([that run](https://github.com/lantervale/ember/actions/runs/52031886800)). A workflow named "iOS", started by hand, makes `17-controls` an app, starts it in an iPhone's simulator and works it as a finger does: the slider, a check, the panel, a throw of the list, the keyboard, each step changing its own part of the screen, its pictures kept as the run's artifact (ember#1512). The keyboard's height and a field sliding clear of it were seen in a later run, 52051390646, which GitHub marks failed for a check of a temporary branch of the author's, not for the app (ember#1519, #1522).
- **Drawing on demand.** A program with `FramesOnDemand` works on iOS, and was seen in the simulator ([run 52063880338](https://github.com/lantervale/ember/actions/runs/52063880338)): an app at rest draws almost no frame (159 frames in 67 s in that run), wakes at a touch, takes typing, and still answers after a trip to the home screen (ember#1527). What it saves of a battery is not measured. At rest the app now stops the screen's refreshes too: iOS no longer wakes it 60 times a second to hear that there is no frame; a touch, a key, a setting or a frame asked for from any goroutine starts them again. In the simulator a program that asked for one frame a second was woken within 20 ms 171 times in 174 on GitHub's Mac ([run 52075471345](https://github.com/lantervale/ember/actions/runs/52075471345)) and 59 in 60 on the Mac Studio (iOS 27.3), the slowest frame 21 and 23 ms after its ask; the few others came as the app started or sat in the background, where it must not draw, and had their frame once it was back (ember#1615).
- **The user's settings.** A program knows dark mode, less motion, more contrast and the preferred languages, as on the Mac and the web, through `platform.Preferences`, so rules written for them (`prefers-color-scheme` and the others) apply on a phone. In the simulator ([run 52069327644](https://github.com/lantervale/ember/actions/runs/52069327644)) the program logged what it was told: light, then dark, then more contrast, then less motion, each changed from outside while it ran, and all three kept at the next launch; the language was en-US. A change of language while the program runs was not tried (ember#1583).
- **2D lights.** A game lit by 2D lights draws in the iPhone's simulator: the renderer asks the device how long a uniform buffer it binds and draws as many lights as fit, 128 at the simulator's 16 KB, 256 where there is room as on a desktop, and a program with more is told once ([run 52066544547](https://github.com/lantervale/ember/actions/runs/52066544547); ember#1572). What a real phone allows is not measured.
- **The build.** On a Mac with Xcode, the app builds, links and is signed ad hoc, for the simulator and for a phone.
- **A press the system takes.** iOS opened Settings over an app while a finger was held on an element that held the pointer, in the simulator (iPhone 17, iOS 27.3, on the Mac Studio): the element heard a cancel and no release, and a tap once back in the app was a normal tap (ember#1596; [`ui.OnPointerCancel`](../05-ui/04-events.md)).
- **A finger lifted in the frame of its last move.** On the same simulator slowed to 300 ms a frame, a slider let go at 20 % ended at 20 % and a list under a finger scrolled; without the change the slider stopped at 25 % and the list did not move (ember#1608).
- **A field in an iframe.** Tapped low on the screen in the simulator, it slid clear of the keyboard as a field of the page does (ember#1601).
- **The plain Go.** The fingers, a finger scrolling and throwing, the notch's insets and a page at an iPhone's size are tested on a desktop, with no phone.

## What is not proven

- **A real phone.** Nothing has run on one: a phone takes an app signed with an Apple account.
- **A swipe up from the screen's edge.** iOS keeps that touch for itself, and the app heard nothing at all, not even a cancel (run 52075471345): a program cannot tell it from no touch. That a cancelled press clicks nothing, drops nothing and chooses nothing is tested on a desktop; the simulator run had a plain `div`, which clicks for no touch.
- **A keyboard plugged into the phone.** It is tested in Go only, never in the simulator.
- **The logs on iOS.** An app keeps its errors and its last crash in its own files (below); what the simulator showed of that folder was not seen yet.
- **A change that breaks the iOS app.** A pull request's CI has no Mac, so it does not build the app: a change to `platform.Backend` can break it unseen until the workflow run by hand.

## What is not there

- The system's corrections and capitals on the keyboard.
- Text being composed, in the languages that compose it.
- Hovering and a right button, which a finger has no gesture for.

## The keyboard and the logs

The phone's keyboard comes up while a text field has the caret, and goes with it. What it types, its erase and its return reach the window's input as on a desktop; a plugged-in keyboard gives its keys too, held and repeated (ember#1512). Japanese and the other languages that compose come once the word is finished: composing is not there.

A page can stand on the keyboard: `style.KeyboardHeight()` in Go and `env(keyboard-inset-height)` in CSS are its whole height from the window's bottom edge, the home bar's included, and 0 with no keyboard and on a desktop; a program reads it as `win.SafeArea().Keyboard` (ember#1519). A keyboard that floats or is split, on an iPad, counts for 0. A page that does not stand on it does not need to: a page whose text field is under the keyboard slides up until the field is clear, and back when the keyboard goes; only the drawing moves, and `BoxOf` answers in the window's points, the slide counted (ember#1522). It does so for a field in an iframe too, in an iframe inside another, and at any zoom of either page (ember#1601).

An app keeps the errors ember prints in `errors.log` and a crash in `crash.log`, in its own `Library/Application Support`, and the crash of the run before in `crash.last.log`; `EMBER_CRASH_DIR` names another folder, as on a desktop. An empty `crash.log` stays after a good run, since iOS ends an app without a word. A Document's warnings (`doc.Warnings()`) are printed on iOS too, and show while the error log is open (ember#1514). `crash.log` holds what the Go runtime says, without the machine's description a desktop's has.

## Build and run

On a Mac with Xcode, `task package:ios PKG=./examples/17-controls NAME=controls` makes the app for the simulator, in `dist/controls-ios-simulator`. With a simulator started from Xcode:

```sh
xcrun simctl install booted dist/controls-ios-simulator/controls.app
xcrun simctl launch --console booted dev.ember.controls
```

`DEVICE=phone` makes it for a phone: `SIGN_AS` names the certificate and `PROFILE` the provisioning profile's file. The packaging script fetches the WebGPU library for the simulator or the phone when it is not there, and the app carries it in its `Frameworks` ([where a game finds the library](../01-getting-started/README.md#where-a-game-finds-the-library)).

## What a program sees

A program's `main` is the same as on a desktop: `ember.New()` takes the phone's platform from `GOOS` ([decision 0313](../99-decisions/0313-on-a-phone-a-program-is-one-view-and-the-first-finger-its-pointer.md)).

- **One view.** The primary window is the whole screen, whatever size the program asked for.
- **Fingers.** Every finger is a touch, in window points (`input.Touchscreen`; [Touch](../08-input/06-touch.md)). The first finger down is also the pointer, with its left button, so what works with one mouse button works at once; when it lifts, nothing stays hovered. A finger that moves scrolls what is under it and throws it ([a finger on a page](../08-input/06-touch.md#a-finger-on-a-page)). A finger that moves and lifts within one frame still takes what it holds along first, so a slider ends where the finger left it. When the system takes a press for itself, as iOS does when another app opens over it, the element that holds the pointer, or else the one under the finger, hears `ui.OnPointerCancel` in place of its release, and nothing is clicked ([Events](../05-ui/04-events.md)); `Input().Released(MouseLeft)` still reads true for it.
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
