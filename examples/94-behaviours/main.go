// Behaviours: an element of no HTML tag given what a control does, with
// -behaviour and its name, and the events it sends printed as they come.
//
//	go run ./examples/94-behaviours -behaviour press
package main

import (
	"flag"
	"log"
	"slices"
	"strings"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/kit"
)

const (
	windowWidth  = 320
	windowHeight = 160
)

// behaviours builds the element shown for each behaviour, by its name.
func behaviours() map[string]func(*ui.Document) *ui.Node {
	return map[string]func(*ui.Document) *ui.Node{
		"check":       check,
		"choose":      calling,
		"disclose":    questing,
		"edit-line":   naming,
		"edit-number": pricing,
		"edit-text":   noting,
		"label":       setting,
		"modal":       quitting,
		"picture":     framing,
		"press":       press,
		"progress":    loading,
		"range":       volume,
	}
}

func main() {
	name := flag.String("behaviour", "press", "the behaviour to show: "+strings.Join(names(), ", "))
	flag.Parse()
	build, ok := behaviours()[*name]
	if !ok {
		log.Fatalf("no behaviour %q; try one of %s", *name, strings.Join(names(), ", "))
	}

	win := platform.NewWindow(
		platform.Title("ember · "+*name),
		platform.Size(windowWidth, windowHeight),
		platform.FixedSize(),
		platform.Background(color.Hex("#1d1a22")),
	)
	win.Add(page(build))

	ember.New().AddEntities(win).MustRun()
}

// page is a Document showing what build makes in the middle of the window.
func page(build func(*ui.Document) *ui.Node) *ui.Document {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		css.Stylesheet(sheets, "behaviours.css"),
	)
	doc.Body().Append(build(doc))

	return doc
}

func names() []string {
	var all []string
	for name := range behaviours() {
		all = append(all, name)
	}
	slices.Sort(all)

	return all
}
