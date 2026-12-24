package ui

import "github.com/lantervale/ember/internal/conditions"

// StyleText is what a Document asks of the CSS language for the CSS text
// HTML holds: an img's sizes and a source's media here, a copy's styles and
// a style attribute next (ember#867, step 8). The language plugs one in
// once, at its init (PlugStyleText); a Document without one has HTML
// without CSS: sizes and media are ignored.
//
// It is public, and in ui rather than ember/internal, because the one who
// plugs it in is another package of the module (css), and a program may
// plug its own; nothing of ember/internal can be named from outside. A
// working name until the cut (decision 0299).
type StyleText interface {
	// SlotWidth is the width the sizes text gives a picture's slot in m, in
	// CSS pixels; auto is the width the img was laid out at, negative
	// before its layout, which skips the entries that say auto.
	SlotWidth(sizes string, m conditions.Media, auto float32) float32
	// MediaHolds reports whether a source's media text holds in m; an
	// empty text does, a malformed one never.
	MediaHolds(media string, m conditions.Media) bool
}

// PlugStyleText sets the language of the CSS text HTML holds, for every
// Document; the last call wins. css calls it at its init.
func PlugStyleText(l StyleText) {
	styleText = l
}

//nolint:gochecknoglobals // the one language of a process, set once at init
var styleText StyleText = noStyleText{}

// noStyleText is the Document's answer without the language: HTML without
// CSS, where a slot is as wide as the viewport and every source's media
// holds.
type noStyleText struct{}

func (noStyleText) SlotWidth(_ string, m conditions.Media, _ float32) float32 {
	return m.Width
}

func (noStyleText) MediaHolds(string, conditions.Media) bool {
	return true
}
