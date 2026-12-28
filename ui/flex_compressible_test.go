package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A text input or a range is compressible: in a flex row with no room
// left, its percentage width counts as nothing at its narrowest, so it
// shrinks to the room left, as far as what its width says apart from the
// percentage. Chrome's numbers, from WPT's flex-item-compressible-001.
func TestACompressibleControlShrinksPastItsPercentageWidth(t *testing.T) {
	sheet := css.CSS(`.row {
	display: flex;
	width: 300px;
	height: 40px;
}

.spacer {
	flex: 0 0 200px;
}

input {
	font: 20px/1 monospace;
	appearance: none;
	border: 0;
	padding: 0;
	margin: 0;
}

.percent {
	width: 100%;
}

.calc {
	width: calc(100%);
}

.mixed {
	width: calc(140px + 100%);
}`)
	doc := usual.Document(sheet)

	cases := []struct {
		kind, width string
		want        float32
	}{
		{"text", "percent", 100},
		{"range", "percent", 100},
		{"text", "calc", 100},
		{"range", "calc", 100},
		{"text", "mixed", 140},
		{"range", "mixed", 140},
	}
	inputs := make([]*ui.Node, len(cases))
	for i, c := range cases {
		inputs[i] = html.Input(
			ui.Type(c.kind),
			ui.Class(c.width),
		)
		row := html.Div(
			ui.Class("row"),
			html.Div(ui.Class("spacer")),
			inputs[i],
		)
		doc.Body().Append(row)
	}

	doc.Layout(geom.V2(800, 600))

	for i, c := range cases {
		assert.InDelta(t, c.want, doc.BorderBox(inputs[i]).W, 0.01, "a %s input %s wide", c.kind, c.width)
	}
}
