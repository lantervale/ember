// The architect's inspector mockup A: a tile's properties and objects in
// name | value | type rows, for the pixel comparison with Chrome.
package main

import (
	_ "embed"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

//go:embed mocka.css
var sheet []byte

const w, h = 520, 720

func sel(placeholder string, chosen string, items ...string) *ui.Node {
	args := []ui.Arg{}
	if placeholder != "" {
		args = append(args, ui.Placeholder(placeholder))
	}
	for _, it := range items {
		o := []ui.Arg{ui.Text(it)}
		if it == chosen {
			o = append(o, ui.Selected())
		}
		args = append(args, html.Option(o...))
	}
	return html.Select(args...)
}

func row(name string, value *ui.Node, typ string) *ui.Node {
	return html.Div(ui.Class("row"),
		html.Span(ui.Class("name"), ui.Text(name)),
		value,
		html.Span(ui.Class("type"), ui.Text(typ)),
	)
}

func field(v, placeholder string) *ui.Node {
	if v == "" {
		return html.Input(ui.Placeholder(placeholder))
	}
	return html.Input(ui.Value(v))
}

func pair(a, b string) *ui.Node {
	return html.Div(ui.Class("pair"), html.Input(ui.Value(a)), html.Input(ui.Value(b)))
}

func page() *ui.Document {
	doc := usual.Document(css.Stylesheet(fstest.MapFS{"mocka.css": {Data: sheet}}, "mocka.css"))
	doc.Body().Append(html.Section(ui.Class("panel"),
		html.Details(ui.Open(),
			html.Summary(ui.Text("tile 0")),
			html.Div(ui.Class("row", "head"),
				html.Span(ui.Text("NAME")), html.Span(ui.Text("VALUE")), html.Span(ui.Text("TYPE"))),
			html.Div(ui.Class("group"), ui.Text("properties")),
			row("solid", sel("", "true", "false", "true"), "bool"),
			row("tall", sel("false (default)", "", "false", "true"), "bool"),
			row("shadow", sel("cast (default)", "", "cast", "none"), "string"),
			row("occluder_group", sel("0 (default)", "", "0", "1", "2"), "int"),
			row("height", field("64", ""), "float"),
			row("emissive", field("", "0"), "float"),
			row("animation", html.Span(ui.Class("none"), ui.Text("none")), ""),
			html.Hr(),
			html.Div(ui.Class("group"), ui.Text("objectgroup")),
			html.Div(ui.Class("object"),
				html.Div(ui.Class("title"), ui.Text("object 1")),
				row("type", sel("", "body", "none", "shadow", "body"), ""),
				row("shape", sel("", "rectangle", "rectangle", "ellipse", "polygon"), ""),
				row("x · y", pair("0", "0"), ""),
				row("width · height", pair("16", "20"), ""),
			),
			html.Div(ui.Class("row", "line"),
				html.Span(ui.Class("name"), ui.Text("▸ object 2")),
				html.Span(ui.Class("summary"), ui.Text("shadow · rectangle · 0,0 · 16×16")),
				html.Span(),
			),
			html.Hr(),
			html.Div(ui.Class("actions"),
				sel("+ Add object", "", "rectangle", "ellipse", "polygon"),
				html.Button(ui.Class("danger"), ui.Text("Delete object")),
			),
		),
	))
	return doc
}

func main() { pages.Run(page(), w, h) }
