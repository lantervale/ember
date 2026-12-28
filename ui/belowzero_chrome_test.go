//go:build chrome

package ui_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

type belowZeroValue struct{ property, value string }

func belowZeroValues() []belowZeroValue {
	const below = "calc(10px - 40px)"

	values := []belowZeroValue{
		{"padding-left", "calc(5% - 10%)"},
		{"padding-left", "calc(5% - 40px)"},
		{"padding-left", "min(5% - 40px, 10px)"},
		{"min-width", "calc(5% - 40px)"},
		{"border-top-right-radius", "calc(5% - 10%)"},
		{"background-size", below + " 5px"},
		{"box-shadow", "red 1px 2px " + below},
		{"text-shadow", "red 1px 2px " + below},
		{"filter", "blur(" + below + ")"},
		{"filter", "brightness(calc(1 - 3))"},
		{"filter", "drop-shadow(red 1px 2px " + below + ")"},
		{"backdrop-filter", "blur(" + below + ")"},
		{"font-size", "calc(5% - 10%)"},
		{"clip-path", "circle(" + below + ")"},
		{"clip-path", "inset(1px round " + below + ")"},
		{"flex-grow", "calc(1 - 3)"},
		{"text-decoration-thickness", "-30px"},
		{"overflow-clip-margin", "-10px"},
		{"overflow-clip-margin", "-10px content-box"},
		{"overflow-clip-margin", "-10px padding-box"},
		{"overflow-clip-margin", "-10px border-box"},
	}
	for _, property := range []string{
		"width", "height", "min-width", "min-height", "max-width", "max-height",
		"padding-top", "padding-right", "padding-bottom", "padding-left", "scroll-padding-top",
		"border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
		"outline-width", "column-rule-width", "row-rule-width", "-webkit-text-stroke-width",
		"border-top-left-radius", "border-spacing", "row-gap", "column-gap", "flex-basis", "column-width",
		"column-height", "fit-tolerance", "perspective", "tab-size", "line-height", "font-size",
		"border-image-width", "border-image-outset", "mask-border-width", "mask-border-outset",
		"contain-intrinsic-width", "shape-margin", "grid-auto-columns", "text-decoration-thickness",
		"margin-left", "outline-offset", "letter-spacing", "scroll-margin-top", "text-indent",
	} {
		values = append(values, belowZeroValue{property: property, value: below})
	}

	return values
}

// A calculation below zero computes to 0 where the property takes no negative
// value, and stays below where it does, as Chrome's getComputedStyle reads it.
func TestACalculationBelowZeroComputesAsChromes(t *testing.T) {
	values := belowZeroValues()
	properties := make([]string, len(values))
	boxes := make([]*ui.Node, len(values))
	doc := usual.Document(css.CSS("body { margin: 0; width: 400px }"))
	for i, v := range values {
		properties[i] = v.property
		boxes[i] = html.Div(css.Style("border: 0 solid; column-rule-style: solid; outline-style: solid; " +
			v.property + ": " + v.value))
		doc.Body().Append(boxes[i])
	}
	names, err := json.Marshal(properties)
	require.NoError(t, err)

	size := geom.V2(400, 600)
	read := `const names = ` + string(names) + `;
		return [...document.querySelectorAll("body > div")].map(
			(box, i) => getComputedStyle(box).getPropertyValue(names[i]))`
	out, err := uichrome.Eval(doc, size, read)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(out, &want))
	require.Len(t, want, len(values))

	doc.Layout(size)
	for i, v := range values {
		if want[i] == "" {
			t.Logf("Chrome has no %s", v.property)

			continue
		}
		got, _ := css.ComputedValue(doc, boxes[i], v.property)
		inChromesColours := strings.ReplaceAll(got, "#ff0000", "rgb(255, 0, 0)")
		assert.Equal(t, want[i], inChromesColours, "%s: %s", v.property, v.value)
	}
}

// Boxes under a calculation below zero lie where Chrome lays them.
func TestACalculationBelowZeroLaysOutAsChromes(t *testing.T) {
	const below = "calc(10px - 40px)"

	doc := usual.Document(css.CSS("body { margin: 0; width: 400px }"))
	for _, rule := range []string{
		"padding: " + below,
		"padding: calc(5% - 40px)",
		"padding: min(5% - 40px, 10px)",
		"border: " + below + " solid",
		"border-top: " + below + " solid; padding-left: 7px",
		"width: calc(5% - 40px)",
		"width: calc-size(fit-content, size - 10px)",
		"width: calc-size(fit-content, size * 2 - 5%)",
		"width: calc-size(max-content, size - 10px)",
		"width: calc-size(fit-content, size - 140px)",
		"min-height: " + below,
		"display: grid; grid-template-columns: " + below + " 1fr",
		"display: grid; grid-template-columns: calc(5% - 40px) 1fr",
		"display: grid; grid-template-columns: fit-content(" + below + ") 1fr",
		"display: grid; grid-auto-flow: column; grid-auto-columns: " + below,
		"display: flex; gap: " + below,
		"display: flex; gap: calc(5% - 40px)",
		"display: table; border-spacing: " + below,
		"columns: 2; column-gap: " + below,
		"line-height: " + below,
	} {
		box := html.Div(
			css.Style(rule),
			html.Div(ui.Text("one")),
			html.Div(ui.Text("two")),
		)
		doc.Body().Append(box)
	}

	uichrome.Match(t, doc, geom.V2(400, 600))
}
