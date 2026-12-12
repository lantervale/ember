//go:build !darwin

package desktop

// watchOpened does nothing outside macOS for now: no system hands the
// program files or links to open, so platform.FilesOpened and LinkOpened
// are never emitted there.
func watchOpened() {}
