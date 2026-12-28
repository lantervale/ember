// A font in Go: a font file the program holds, given to the Document under a family name
// with ui.FontFace, and a label drawn in it. No CSS text, no fetcher, no import of css.
//
//	go run ./examples/66-font-in-go
package main

import (
	"embed"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

//go:embed silkscreen.ttf
var files embed.FS

func main() {
	win := platform.NewWindow(
		platform.Title("ember · a font in Go"),
		platform.Size(480, 120),
		platform.FixedSize(),
	)
	doc := newDocument()
	win.Add(doc)

	ember.New().
		AddEntities(win).
		MustRun()
}

// newDocument is a Document that knows the family "Silkscreen", and a label that is set in it.
func newDocument() *ui.Document {
	doc := kit.NewDocument(
		ui.FontFace("Silkscreen", files, "silkscreen.ttf"),
	)

	title := kit.Label(
		"Hello, Silkscreen",
		ui.ID("title"),
		ui.Styled(
			style.FontFamily([]string{"Silkscreen"}),
			style.FontSize(style.Px(28)),
		),
	)
	doc.Body().Append(kit.Panel(kit.Padding(16), title))

	return doc
}
