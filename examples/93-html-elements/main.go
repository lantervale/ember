// HTML elements: each ui element alone in a window, in its own look
// before any theme, with -element and its tag, and the events it sends
// printed as they come.
//
//	go run ./examples/93-html-elements -element p
package main

import (
	"flag"
	"log"
	"slices"
	"strings"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	_ "github.com/lantervale/ember/ui/svg" // the svg element's pictures
)

func main() {
	only := flag.String("element", "p", "the element to show, by its tag: "+strings.Join(names(), ", "))
	flag.Parse()
	e, ok := elements()[*only]
	if !ok {
		log.Fatalf("no element %q; try one of %s", *only, strings.Join(names(), ", "))
	}

	doc := page(e)
	w, h := e.size(doc)
	win := platform.NewWindow(
		platform.Title("ember · "+*only),
		platform.Size(w, h),
		platform.FixedSize(),
		platform.Background(color.Hex("#ffffff")),
	)
	win.Add(doc)

	ember.New().AddEntities(win).AddSystems(&Pointer{doc: doc}).MustRun()
}

// page is a Document showing e on its own, 16 points from the window's
// edges with body's 8.
func page(e element) *ui.Document {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		ui.Images(pictures()),
	)
	shown := e.build(doc)
	logEvents(shown)
	padded := ui.Styled(style.Padding(style.Px(8)))
	doc.Body().Append(html.Div(padded, shown))
	return doc
}

// logEvents prints what the player does with each element under root,
// through its callbacks.
func logEvents(root *ui.Node) {
	logEventsOf(root)
	for n := range root.Descendants() {
		logEventsOf(n)
	}
}

func logEventsOf(n *ui.Node) {
	ui.On(n, ui.EventClick, func(e ui.Event) { log.Printf("clicked %s %q", e.Node.TagName(), e.Node.Text()) })
	ui.On(n, ui.EventInput, func(e ui.Event) { log.Printf("edited %s", e.Node.TagName()) })
	ui.On(n, ui.EventChange, func(e ui.Event) { log.Printf("changed %s", e.Node.TagName()) })
	ui.On(n, ui.EventToggle, func(e ui.Event) { log.Printf("toggled %s", e.Node.TagName()) })
	ui.On(n, ui.EventClose, func(e ui.Event) { log.Printf("closed %s %q", e.Node.TagName(), e.Value) })
	ui.On(
		n,
		ui.EventSort,
		func(e ui.Event) { log.Printf("sorted column %d, descending %v", e.Column, e.Descending) },
	)
}

func names() []string {
	var all []string
	for name := range elements() {
		all = append(all, name)
	}
	slices.Sort(all)
	return all
}
