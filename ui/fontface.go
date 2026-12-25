package ui

import (
	"fmt"
	"io/fs"

	"github.com/lantervale/ember/internal/fontfaces"
)

// FontFace gives a Document the font file of files under the name family, which
// style.FontFamily and font-family then take. It is TrueType, OpenType, WOFF or WOFF2,
// and read at once.
//
//	ui.FontFace("Silkscreen", art, "fonts/Silkscreen-Regular.ttf")
//
// It draws the family at every weight and style, a bold or an italic made up from it,
// as an @font-face that says no more than its family and file. An @font-face of a sheet
// with the same family wins over it. A file that is missing or is no font, and
// an empty family, are in Warnings, and the text shows in the next family of its list.
func FontFace(family string, files fs.FS, file string) DocumentOption {
	return later(func(d *Document) {
		if family == "" {
			d.warn(fmt.Errorf("ui: font %s: no family name", file))
			return
		}

		data, err := fs.ReadFile(files, file)
		if err != nil {
			d.warn(fmt.Errorf("ui: font %q: %w", family, err))
			return
		}

		described := fontfaces.Initial()
		described.Family = family

		face, err := d.faceOf(described, data)
		if err != nil {
			d.warn(fmt.Errorf("ui: font %q: %s: %w", family, file, err))
			return
		}

		d.pageFonts.given = append(d.pageFonts.given, face)
	})
}
