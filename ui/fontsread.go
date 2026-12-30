package ui

import "github.com/lantervale/ember/caches"

// fontsRead is what a Document read of font files as one cache of its (caches.Cache): where each
// glyph is and how text is shaped, once to measure it and once to draw it. The letters drawn are
// pageAtlases.
type fontsRead struct {
	d *Document
}

func (f fontsRead) Stats() caches.Stats {
	measuring := f.d.fonts.Held()
	stats := caches.Stats{
		Name:    "fonts read",
		Entries: measuring.Files,
		Bytes:   measuring.Bytes,
	}

	for _, face := range f.d.pageFonts.drawn {
		if face != nil {
			stats.Entries++
			stats.Bytes += face.Held()
		}
	}

	return stats
}

// Empty lets go of nothing yet: that comes with a limit (ember#2102).
func (f fontsRead) Empty() {}
