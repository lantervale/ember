# ember on a phone

A program made with ember builds as an iOS app and runs in the iOS simulator. This page says what is proven, what is not, and how a program is written for a screen with a finger on it. Android is a plan and nothing more.

## What is proven

- **In the simulator.** `examples/17-controls`, built as an iOS app, ran on an iPhone 17 with iOS 26.5 on GitHub's macOS machine, drawn on Metal. Three taps from Apple's UI test tool moved the slider, ticked a box and opened the save slots ([the run](https://github.com/lantervale/ember/actions/runs/52031886800)). It was the example before it filled the screen: that is not yet seen there.
- **The build.** On a Mac with Xcode, the app builds, links and is signed ad hoc, for the simulator and for a phone.
- **The plain Go.** The fingers, the notch's insets and a page at an iPhone's size are tested on a desktop, with no phone: a tap shorter than a frame, the first finger as the pointer, `env()` and the sheet's conditions, the settings of `17-controls` kept clear of what the phone covers.

## What is not proven

- **A real phone.** Nothing has run on one: a phone takes an app signed with an Apple account.
- **The keyboard.** No keyboard comes up when a text field has the caret, so nothing can be typed in on a phone.
- **A finger scrolling a page.** A page does not scroll under a finger yet; a pull request for it is open (ember#1493).
- **What UIKit says of the notch and the home bar.** The insets were tested by hand-made values; the first run in the simulator will show what the system gives.
- **A change that breaks the iOS app.** A pull request's CI has no Mac, so it does not build the app: a change to `platform.Backend` can break it unseen until a workflow run by hand.
- **Hovering, a right button, the wheel and dark mode.** A phone has no gesture for them yet, and the app draws every frame, `FramesOnDemand` or not.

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
- **Fingers.** Every finger is a touch, in window points (`input.Touchscreen`; [Touch](../08-input/06-touch.md)). The first finger down is also the pointer, with its left button, so what works with one mouse button works at once; when it lifts, nothing stays hovered.
- **A swipe to another app** lets the button go outside the window: nothing is clicked.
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
