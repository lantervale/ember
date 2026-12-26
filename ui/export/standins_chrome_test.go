//go:build chrome

package export_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// controlsSheet draws controls of no HTML tag by their names; the rules on tags after it
// reach none of them.
const controlsSheet = `
x-field, x-area, x-pick {
	display: inline-block;
	width: 120px;
	padding: 3px 7px;
	border: 1px solid #888;
	font: 16px/20px Go;
}

x-field {
	white-space: nowrap;
	overflow: clip;
}

x-area {
	height: 60px;
	white-space: pre-wrap;
	overflow: auto;
}

x-check {
	display: inline-block;
	width: 16px;
	height: 16px;
	border: 1px solid #888;
}

x-panel {
	display: block;
	width: 200px;
	padding: 10px;
}

x-panel:not([open]) {
	display: none;
}

x-fold, x-bar {
	display: block;
	padding: 4px;
}

x-table {
	display: table;
	border-spacing: 0;
}

x-rows {
	display: table-row-group;
}

x-row {
	display: table-row;
}

x-cell {
	display: table-cell;
	padding: 4px 8px;
}

input, textarea, select, dialog, details, summary, table, td {
	margin: 30px;
	padding: 30px;
}
`

func TestControlsOfNoTagStandInChromeWhereEmberPutsThem(t *testing.T) {
	line := func(nodes ...ui.Arg) *ui.Node { return html.Div(nodes...) }
	cell := func(text string, args ...ui.Arg) *ui.Node {
		return ui.Element("x-cell", append(args, ui.Text(text))...)
	}
	cases := map[string][]*ui.Node{
		"fields": {
			line(ui.Text("Name "), ui.Element("x-field", ui.EditLine(), ui.Value("Heron")), ui.Text(" after")),
			line(ui.Text("Note "), ui.Element("x-area", ui.EditText(), ui.Text("Once\nupon")), ui.Text(" after")),
			line(ui.Element("x-check", ui.Check(), ui.Checked(true)), ui.Text(" after")),
		},
		"a choice": {
			line(
				ui.Text("Bow "),
				ui.Element("x-pick", ui.Choose(), ui.Element("x-offer", ui.Option(), ui.Text("Wand"))),
				ui.Text(" after"),
			),
		},
		"a closed panel and a fold": {
			ui.Element("x-panel", ui.Modal(), ui.Text("Closed")),
			ui.Element("x-fold", ui.Disclose(), ui.Open(),
				ui.Element("x-bar", ui.Discloser(), ui.Text("Bar")),
				html.Div(ui.Text("Inside")),
			),
			html.Div(ui.Text("After")),
		},
		"a table with a span": {
			ui.Element("x-table", ui.Element("x-rows",
				ui.Element("x-row", cell("Name"), cell("Size"), cell("Kind")),
				ui.Element("x-row", cell("walls.tsj and floor.tsj", ui.Attr("colspan", "2")), cell("tiles")),
			)),
		},
		"a table of rows alone": {
			ui.Element("x-table", ui.Element("x-row", cell("Name"), cell("Size"))),
		},
	}
	for name, nodes := range cases {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(controlsSheet))
			d.Body().Append(nodes...)

			r := uichrome.Match(t, d, geom.V2(600, 400))

			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			assert.Empty(t, d.Warnings())
		})
	}
}
