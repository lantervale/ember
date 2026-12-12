//go:build !darwin

package desktop

// Only macOS locks the pointer for now: elsewhere a window is no
// platform.PointerLocker, so the pointer stays free when a program asks to
// lock it.
