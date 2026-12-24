// Package styletext is the one place where the CSS language plugs in its
// reading of the CSS text HTML holds: an img's sizes and a source's media
// now, a copy's styles and the style attribute next (ember#867, step 8).
// The language plugs itself in at its init; without it a Document has
// HTML without CSS, and that text is ignored.
package styletext

import "github.com/lantervale/ember/internal/conditions"

// Language reads the CSS text HTML holds for a Document.
type Language interface {
	// SlotWidth is the width the sizes text gives a picture's slot in m, in
	// CSS pixels; auto is the width the img was laid out at, negative
	// before its layout, which skips the entries that say auto.
	SlotWidth(sizes string, m conditions.Media, auto float32) float32
	// MediaHolds reports whether a source's media text holds in m; an
	// empty text does, a malformed one never.
	MediaHolds(media string, m conditions.Media) bool
}

// Plug sets the language every Document reads that text with; nil puts
// back HTML without CSS. It is called at init only, by the language
// (css) and by a test binary: it is not locked, and a Document reads
// Current on its own frame.
func Plug(l Language) {
	if l == nil {
		l = none{}
	}
	current = l
}

// Current is the language plugged in, HTML without CSS until one is.
func Current() Language {
	return current
}

//nolint:gochecknoglobals // the one language of a process, set at init
var current Language = none{}

// none is HTML without CSS: a slot is as wide as the viewport and every
// source's media holds.
type none struct{}

func (none) SlotWidth(_ string, m conditions.Media, _ float32) float32 {
	return m.Width
}

func (none) MediaHolds(string, conditions.Media) bool {
	return true
}
