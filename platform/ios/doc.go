// Package ios runs a World in an iOS app: the primary window is the app's one
// full-screen view, drawn through WebGPU on Metal, a frame at each refresh of
// the display. ember.New picks it for a program built with GOOS=ios.
//
// Every finger is a touch of the window's input (input.Touchscreen, in
// points). The first one down is also the pointer and its left button, so
// what is made for a mouse works by touch.
//
// The screen's keyboard shows while a text field has the caret. Text an input method
// composes, Japanese among others, comes only once finished. A plugged-in keyboard's
// keys are the window's at any time.
//
// In the background the World stands still: iOS ends an app that draws there.
// An app does not end itself for its user, but a World that quits ends it.
//
// UIKit never gives the program its thread back, so nothing after the World's
// Run is reached, deferred calls neither.
//
// The errors the engine prints are in errors.log and a crash in crash.log, in the app's
// Library/Application Support; the crash before that one is in crash.last.log.
//
//	EMBER_CRASH_DIR=folder  keep those logs in folder
//	EMBER_CAPTURE=shot.png  save frame EMBER_CAPTURE_FRAME (default 120), drawn
//	                        at a fixed step, then quit, as on desktop
package ios
