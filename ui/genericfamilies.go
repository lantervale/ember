package ui

import (
	"github.com/lantervale/ember/ui/internal/fonts"
)

// Families are the families a Document draws the generic families with,
// the first it has of each list: a face of the engine, of an
// @font-face, or of the machine under SystemFonts. None, or none the
// Document has, leaves the engine's face, Go, and Go Mono for Monospace.
type Families struct {
	Serif, SansSerif, Monospace []string
	// Initial is font-family's initial value, what a page that names no
	// family draws with, and a list of families the Document lacks.
	Initial []string
}

// GenericFamilies has the Document draw serif, sans-serif and monospace,
// and font-family's initial value, with f's families, as a browser draws
// them with its standard fonts: Chrome on macOS, Times, Helvetica and
// Courier, the initial value Times. The initial value computes to
// Initial's list, sans-serif without one (decision 0281).
func GenericFamilies(f Families) DocumentOption {
	return func(d *Document) {
		generics := fonts.Generics{
			Serif:     f.Serif,
			SansSerif: f.SansSerif,
			Monospace: f.Monospace,
			Initial:   f.Initial,
		}
		d.fonts.SetGenerics(generics)
		if len(f.Initial) == 0 {
			return
		}
		d.trans.SetInitialFamily(f.Initial)
		d.initialFont.Family = f.Initial
	}
}
