// Package fontconfig asks the font library of a Linux desktop, where it is installed, for the machine's fonts in
// the order it would have them for a language: what Chrome there takes the font of a letter from.
package fontconfig

// Font is one font of the machine: its file, and which of a collection's it is.
type Font struct {
	Path  string
	Index int
}
