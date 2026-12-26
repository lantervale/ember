// Selectors in Go: a selector is a value, built from Go with no text. The
// program builds a few, prints each in the text of CSS with its weight, and
// says which elements of a page it picks.
//
// It links no CSS parser, so its Document takes html's sets without the kit's
// (kit.Base): the kit still writes some of its rules as CSS text.
//
//	go run ./examples/95-selectors
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

func main() {
	fmt.Fprint(os.Stdout, report())
}

// report is each group of selectors, then the parts, as the program prints
// them.
func report() string {
	var out strings.Builder

	doc := shop()

	for _, step := range steps() {
		fmt.Fprintln(&out, step.title)

		for _, s := range step.selectors {
			fmt.Fprintln(&out, describe(doc, s))
		}

		fmt.Fprintln(&out)
	}

	fmt.Fprintln(&out, "parts")

	for _, p := range parts() {
		fmt.Fprintf(&out, "%-34s %v\n", p, p.Specificity())
	}

	return out.String()
}

// step is a group of selectors shown together.
type step struct {
	title     string
	selectors []selector.Selector
}

func steps() []step {
	return []step{
		{"begin", begin()},
		{"narrow", narrow()},
		{"join", join()},
		{"states", states()},
		{"a value", value()},
	}
}

// shop is the page the selectors are tried on: a menu of what a lantern shop
// sells, then a checked box. Its states, :disabled and :checked among them,
// are known once the Document has laid itself out.
func shop() *ui.Document {
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			html.Controls(),
		),
	)

	menu := html.Ul(
		ui.ID("menu"),
		named("menu"),
		html.Li(ui.Class("item"), named("lantern")),
		html.Li(ui.Class("item"), ui.Class("off"), named("torch")),
		html.Li(ui.Class("item"), named("rope")),
		html.Button(ui.Class("item"), ui.Disabled(), named("buy")),
	)
	doc.Body().Append(menu)

	gift := html.Input(
		ui.Type("checkbox"),
		ui.Checked(true),
		named("gift"),
	)
	doc.Body().Append(gift)

	doc.Layout(geom.V2(320, 200))

	return doc
}

// describe is the selector in the text of CSS, its weight, and the elements
// of the page it picks.
func describe(doc *ui.Document, s selector.Selector) string {
	var picked []string

	doc.Body().Walk(func(n *ui.Node) bool {
		name, named := n.Attr("data-name")
		if named && s.Matches(n) {
			picked = append(picked, name)
		}

		return true
	})

	return fmt.Sprintf("%-34s %v  %s", s, s.Specificity(), strings.Join(picked, ", "))
}

// named gives an element the name the output calls it by.
func named(name string) ui.Arg {
	return ui.Attr("data-name", name)
}
