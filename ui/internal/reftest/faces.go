package reftest

import (
	"os"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// facesOf names the faces the pages are drawn in: "mac" for those of a
// browser on macOS, ember's own otherwise.
const facesOf = "EMBER_REFTEST_FACES"

// InMacFaces reports whether the pages are drawn in a Mac's faces.
func InMacFaces() bool { return os.Getenv(facesOf) == "mac" }

// faces are the options that draw a page in the faces EMBER_REFTEST_FACES
// names: a Mac's installed fonts, the generic families and a page that
// names none in Chrome's, as light draws them. The fonts are found before a
// page is drawn: one shot sooner would be in ember's own.
func faces() []ui.DocumentOption {
	if !InMacFaces() {
		return nil
	}

	chromes := ui.Families{
		Serif:     []string{"Times"},
		SansSerif: []string{"Helvetica"},
		Monospace: []string{"Menlo"},
		Initial:   []string{"Times"},
	}

	fonts.ScanSystem().Wait()

	return []ui.DocumentOption{
		ui.SystemFonts(),
		ui.GenericFamilies(chromes),
	}
}
