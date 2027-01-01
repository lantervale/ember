// Shapes that the rules of the page reach inside svg elements: painted, faded, moved, hidden, by a
// class, a place among others, a variable, what stands above, over their attributes and under their
// styles.
package main

import (
	"embed"
	"slices"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

//go:embed page.css
var files embed.FS

func shape(name string, attributes ...string) *ui.Node {
	n := dom.NewElementNS("http://www.w3.org/2000/svg", name)
	for pair := range slices.Chunk(attributes, 2) {
		n.SetAttr(pair[0], pair[1])
	}

	return n
}

// bars is a chart of three bars in a group, the second with attributes and the third with a style.
func bars(class string) *ui.Node {
	group := shape("g", "class", "bars", "fill", "#0a7")
	group.Append(
		shape("rect", "class", "low", "x", "1", "y", "9", "width", "4", "height", "6"),
		shape("rect", "class", "mid", "x", "6", "y", "5", "width", "4", "height", "10", "fill", "#08f", "stroke", "#024"),
		shape("rect", "class", "high", "x", "11", "y", "1", "width", "4", "height", "14", "style", "fill: #e80"),
	)
	picture := shape("svg", "class", "chart "+class, "viewBox", "0 0 16 16")
	picture.Append(group)

	return picture
}

// borrowing is an icon that shows two symbols of the sheet, one of its own, and a bar that it shows
// itself too: the rules of the icon reach the bar and none of what the uses show, and those of a
// symbol's own shapes reach them there, with a variable of the icon.
func borrowing() *ui.Node {
	symbol := shape("symbol", "id", "own", "viewBox", "0 0 4 4")
	symbol.Append(shape("rect", "width", "4", "height", "4"))
	picture := shape("svg", "class", "chart borrowing", "viewBox", "0 0 16 16")
	picture.Append(
		symbol,
		shape("rect", "id", "bar", "x", "1", "y", "1", "width", "6", "height", "6"),
		shape("use", "href", "#bar", "x", "8", "fill", "#08f"),
		shape("use", "href", "#own", "x", "1", "y", "9", "width", "6", "height", "6", "fill", "#0a7"),
		shape("use", "href", "#lent", "x", "9", "y", "9", "width", "6", "height", "3"),
		shape("use", "href", "#ringed", "x", "9", "y", "12", "width", "6", "height", "4"),
	)

	return picture
}

func sheet() *ui.Node {
	lent := shape("symbol", "id", "lent", "viewBox", "0 0 4 4")
	lent.Append(shape("rect", "width", "4", "height", "4", "fill", "currentcolor"))
	ringed := shape("symbol", "id", "ringed", "viewBox", "0 0 4 4")
	ringed.Append(shape("circle", "class", "ring", "cx", "2", "cy", "2", "r", "1.5"))
	symbols := shape("svg", "class", "sheet", "width", "0", "height", "0")
	symbols.Append(lent, ringed)

	return symbols
}

func main() {
	d := usual.Document(css.Stylesheet(files, "page.css"))
	d.Body().Append(
		sheet(),
		html.Div(ui.Class("row"),
			bars("plain"), bars("painted"), bars("faded"), bars("moved"), bars("hidden"), bars("counted"), bars("gone"),
		),
		html.Div(ui.Class("row", "below"),
			bars("plain"), bars("inheriting"), bars("current"), bars("variable"), bars("outlined"),
			bars("first"), bars("turned"), borrowing(),
		),
	)
	pages.Run(d, 480, 130)
}
