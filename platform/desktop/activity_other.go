//go:build !darwin

package desktop

// beginActivity is for macOS, which slows a program nobody sees: elsewhere nothing is asked.
func beginActivity(string) func() { return func() {} }
