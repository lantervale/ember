// Style in Go by example: the looks people reach for first, each a few
// lines of typed style and the elements it styles, shown alone in a window
// with -look and its name. No CSS text is written anywhere.
//
//	go run ./examples/62-style-by-example -look card
package main

import (
	"flag"
	"log"
	"strings"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func main() {
	only := flag.String("look", "column", "the look to show: "+strings.Join(names(), ", "))
	dark := flag.Bool("dark", false, "answer as a system in its dark scheme does")
	flag.Parse()

	shown, ok := looks()[*only]
	if !ok {
		log.Fatalf("no look %q; try one of %s", *only, strings.Join(names(), ", "))
	}

	win := platform.NewWindow(
		platform.Title("ember · "+*only),
		platform.Size(480, 300),
		platform.FixedSize(),
	)
	win.Add(page(shown, *dark))

	ember.New().
		AddEntities(win).
		MustRun()
}

// look is one thing people reach for first: the sheet that styles it and the
// nodes the sheet is for.
type look struct {
	sheet style.Stylesheet
	nodes []*ui.Node
}

// page is a Document showing a look in the middle of the window, with the
// kit's look under it. A system in its dark scheme is played with dark.
func page(shown look, dark bool) *ui.Document {
	scheme := platform.AppearanceUnknown
	if dark {
		scheme = platform.AppearanceDark
	}

	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(frame(), shown.sheet),
		ui.ColorScheme(scheme),
	)
	for _, node := range shown.nodes {
		doc.Body().Append(node)
	}

	return doc
}

// frame gives the page the whole window, so a look can fill it.
func frame() style.Stylesheet {
	whole := style.Rule(
		selector.Tag("html"),
		style.Height(style.Percent(100)),
	).Also(selector.Tag("body"))

	return style.Sheet("frame", whole)
}
