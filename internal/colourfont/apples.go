package colourfont

import (
	"bytes"
	"math"
)

// macOS draws Apple Color Emoji larger than asked in small text: a quarter larger up to smallPixels, then less
// and less up to plainPixels, from which it draws it as asked.
const (
	smallPixels = 16
	plainPixels = 24
)

// ApplesPixels is how many pixels an em of Apple Color Emoji takes, in width and in height, where ppem are asked.
func ApplesPixels(ppem float32) float32 {
	switch {
	case ppem <= smallPixels:
		return ppem * 1.25
	case ppem < plainPixels:
		return ppem/2 + plainPixels/2
	default:
		return ppem
	}
}

// ApplesWholePixels is ApplesPixels for a glyph's advance and its picture, which take whole ones.
func ApplesWholePixels(ppem float32) float32 {
	return float32(math.Floor(float64(ApplesPixels(ppem)) + 0.5))
}

// ApplesEm is the em the advances of Apple's emoji are of in text of size em, in points, on a screen of pixels
// device pixels a point, 0 for one.
func ApplesEm(em, pixels float32) float32 {
	if pixels <= 0 {
		pixels = 1
	}

	return ApplesWholePixels(em*pixels) / pixels
}

// ApplesDrop is how many pixels lower than the font sets them macOS draws the pictures of Apple Color Emoji where
// ppem are asked: an eighth of an em, and up to a quarter in small text, in whole pixels, a half rounded down.
func ApplesDrop(ppem float32) float32 {
	drop := ppem / 8
	switch {
	case ppem <= smallPixels:
		drop = ppem / 4
	case ppem < plainPixels:
		drop = 6 - ppem/8
	}

	return float32(math.Ceil(float64(drop) - 0.5))
}

// Apples reports whether the font file ttf is Apple Color Emoji.
func Apples(ttf []byte) bool { return namedAppleColorEmoji(directory(ttf)["name"]) }

// Apples reports whether f is Apple Color Emoji.
func (f *Font) Apples() bool { return f != nil && f.apples }

// namedAppleColorEmoji reports whether names, a name table, has the PostScript name of Apple Color Emoji.
func namedAppleColorEmoji(names []byte) bool {
	const name = "AppleColorEmoji"
	wide := make([]byte, 0, 2*len(name))
	for _, letter := range []byte(name) {
		wide = append(wide, 0, letter)
	}

	return bytes.Contains(names, []byte(name)) || bytes.Contains(names, wide)
}
