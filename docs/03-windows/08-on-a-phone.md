# ember on a phone

A program made with ember builds as an iOS app and runs in the iOS simulator. This page says what is proven, what is not, and how a program is written for a screen with a finger on it. Android is a plan and nothing more.

## What is proven

- **In the simulator.** `examples/17-controls`, built as an iOS app, ran on an iPhone 17 with iOS 26.5 on GitHub's macOS machine, drawn on Metal ([the latest run](https://github.com/lantervale/ember/actions/runs/52045677164)). The example fills the screen, clear of the notch and the home bar; a finger throws a list to its end; the phone's keyboard comes up and types. An earlier run had three taps from Apple's UI test tool move the slider, tick a box and open the save slots ([that run](https://github.com/lantervale/ember/actions/runs/52031886800)). The keyboard, and the workflow that runs the simulator by hand, are in ember#1512, which is still open: what main holds is the rest.
- **The build.** On a Mac with Xcode, the app builds, links and is signed ad hoc, for the simulator and for a phone.
- **The plain Go.** The fingers, a finger scrolling and throwing, the notch's insets and a page at an iPhone's size are tested on a desktop, with no phone.

## What is not proven

- **A real phone.** Nothing has run on one: a phone takes an app signed with an Apple account.
- **A swipe to another app.** The fix, that the touch the system takes back clicks nothing, is written and tested on a desktop; it was not seen in the simulator.
- **A keyboard plugged into the phone.**
- **A change that breaks the iOS app.** A pull request's CI has no Mac, so it does not build the app: a change to `platform.Backend` can break it unseen until the workflow run by hand.

## What is not there

- The keyboard's height, so a field low on the screen can end up under it.
- Text being composed, in the languages that compose it.
- Dark mode.
- Hovering and a right button, which a finger has no gesture for.
- `FramesOnDemand`: the app draws every frame.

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
