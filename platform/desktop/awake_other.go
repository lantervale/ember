//go:build !darwin

package desktop

// otherDisplay waits for a backend: only macOS keeps the display awake
// for now, and elsewhere a KeepAwake changes nothing.
type otherDisplay struct{}

func (otherDisplay) hold(string) {}
func (otherDisplay) release()    {}

func systemDisplay() awakeSystem { return otherDisplay{} }
