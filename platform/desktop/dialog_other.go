//go:build !darwin

package desktop

// Only macOS shows the system's file dialogs for now: elsewhere a window
// is no platform.DialogShower, so a dialog asked over it is answered with
// no path at once.
