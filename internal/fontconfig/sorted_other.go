//go:build !linux || !cgo

package fontconfig

// Installed reports whether the machine has the library: never where it is not asked.
func Installed() bool { return false }

// Sorted is none where the library is not asked.
func Sorted(string) []Font { return nil }

// Match is none where the library is not asked.
func Match(string, string) (Font, bool) { return Font{}, false }
