package conditions

// TitleBarArea is the part of a window's title bar a Document drawn under
// it has for its own, beside the system's buttons, in its points: Chrome's
// window controls overlay, read by env(titlebar-area-x), -y, -width and
// -height. Its zero value is none, where the system keeps its title bar
// above the page and those are undefined, as in Chrome without the
// overlay.
type TitleBarArea struct {
	X, Y, Width, Height float32
}
