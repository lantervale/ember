//go:build chrome

package css_test

import (
	"encoding/json"
	"strconv"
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

// A value a script's typed OM sets below zero computes as Chrome's computedStyleMap
// reads it: a corner radius kept, every other property held to 0.
func TestAScriptsValueBelowZeroComputesAsChromes(t *testing.T) {
	type set struct {
		Property string  `json:"property"`
		Number   float64 `json:"number"`
		Unit     string  `json:"unit"`
	}
	sets := []set{
		{"border-top-left-radius", -3.14, "percent"},
		{"border-top-left-radius", -30, "px"},
		{"border-bottom-right-radius", -3.14, "percent"},
		{"border-start-start-radius", -3.14, "percent"},
		{"border-end-end-radius", -30, "px"},
		{"width", -3.14, "percent"},
		{"width", -30, "px"},
		{"padding-left", -3.14, "percent"},
		{"min-height", -30, "px"},
		{"row-gap", -3.14, "percent"},
		{"flex-basis", -30, "px"},
	}
	sent, err := json.Marshal(sets)
	require.NoError(t, err)
	read := `const sets = ` + string(sent) + `;
		return sets.map(({property, number, unit}) => {
			const el = document.createElement("div");
			document.body.appendChild(el);
			el.attributeStyleMap.set(property, new CSSUnitValue(number, unit));
			return String(el.computedStyleMap().get(property));
		});`
	doc := usual.Document(css.CSS("body { margin: 0; width: 400px }"))
	out, err := uichrome.Eval(doc, geom.V2(400, 600), read)
	require.NoError(t, err)
	var chromes []string
	require.NoError(t, json.Unmarshal(out, &chromes))
	require.Len(t, chromes, len(sets))

	for i, s := range sets {
		text := strconv.FormatFloat(s.Number, 'f', -1, 64) + map[string]string{"percent": "%", "px": "px"}[s.Unit]
		box := html.Div(ui.Styled(scripted(t, s.Property+": calc("+text+")")))
		doc.Body().Append(box)
		doc.Layout(geom.V2(400, 600))

		got, _ := css.ComputedValueBeforeLayout(doc, box, physicalCorner(s.Property))
		assert.Equal(t, chromes[i], got, "%s set to %s", s.Property, text)
	}
}

// A box whose corners a script set below zero is drawn with square corners, as Chrome
// draws it.
func TestACornerAScriptSetsBelowZeroIsDrawnAsChromes(t *testing.T) {
	doc := usual.Document(css.CSS("body { margin: 0; width: 400px } div { height: 60px; background: #3c6; margin: 8px }"))
	for _, radii := range []string{
		"border-top-left-radius: calc(-30px)",
		"border-bottom-right-radius: calc(-3.14%)",
		"border-top-left-radius: calc(-30px) calc(-10%)",
	} {
		doc.Body().Append(html.Div(css.Style("border-radius: 20px"), ui.Styled(scripted(t, radii))))
	}

	uichrome.Match(t, doc, geom.V2(400, 300))
}

// physicalCorner is the physical longhand a corner's name computes to, in a left-to-right
// page.
func physicalCorner(property string) string {
	if property == "border-end-end-radius" {
		return "border-bottom-right-radius"
	}

	return property
}
