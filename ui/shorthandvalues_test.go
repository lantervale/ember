package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// computedShorthand is the computed value of the shorthand name of a box
// styled by style.
func computedShorthand(t *testing.T, style, name string) string {
	t.Helper()
	box := html.Div(css.Style(style))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, ok := css.ComputedValue(d, box, name)

	assert.True(t, ok, "%s is read", name)
	return value
}

func TestTheShorthandsOfGapsAlignmentAndFlexAreWrittenShortest(t *testing.T) {
	cases := []struct{ style, name, want string }{
		{"gap: 10px", "gap", "10px"},
		{"gap: normal 10px", "gap", "normal 10px"},
		{"place-items: stretch stretch", "place-items", "stretch"},
		{"place-items: flex-end", "place-items", "flow-end"},
		{"place-content: center start", "place-content", "center start"},
		{"flex: none", "flex", "0 0 auto"},
		{"flex: 2 3", "flex", "2 3 0%"},
		{"font-size: 40px; flex: 2em", "flex", "1 1 80px"},
		{"columns: auto 3", "columns", "3"},
		{"columns: 10px auto", "columns", "10px"},
		{"columns: 3 10px", "columns", "10px 3"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, computedShorthand(t, c.style, c.name), c.style)
	}
}

func TestTheGridLineShorthandsLeaveOutWhatTheirStartSays(t *testing.T) {
	cases := []struct{ style, name, want string }{
		{"grid-row: auto / auto", "grid-row", "auto"},
		{"grid-row: 10 / auto", "grid-row", "10"},
		{"grid-row: a", "grid-row", "a"},
		{"grid-row: a / auto", "grid-row", "a / auto"},
		{"grid-column: 2 j / span 3 k", "grid-column", "2 j / span 3 k"},
		{"grid-area: auto", "grid-area", "auto"},
		{"grid-area: 1 / 90 -a- / auto / auto", "grid-area", "1 / 90 -a-"},
		{"grid-area: auto / i / auto / i", "grid-area", "auto / i"},
		{"grid-area: auto / i / 2 j", "grid-area", "auto / i / 2 j"},
		{"grid-area: auto / i / 2 j / span 3 k", "grid-area", "auto / i / 2 j / span 3 k"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, computedShorthand(t, c.style, c.name), c.style)
	}
}

func TestTheGapRuleShorthandsJoinTheirListsRuleByRule(t *testing.T) {
	cases := []struct{ style, name, want string }{
		{"column-rule: 5px solid rgb(0, 0, 255)", "column-rule", "5px solid #0000ff"},
		{"column-rule: 0px none rgb(255, 0, 255)", "column-rule", "0px #ff00ff"},
		{"row-rule: repeat(auto, 5px solid rgb(255, 255, 0), 10px dotted rgb(0, 128, 0))", "row-rule",
			"repeat(auto, 5px solid #ffff00, 10px dotted #008000)"},
		{"column-rule-width: 1px, 2px; column-rule-style: solid; column-rule-color: red", "column-rule", ""},
		{"rule: 2px solid rgb(0, 255, 0)", "rule", "2px solid #00ff00"},
		{"rule: 2px solid red; row-rule-width: 4px", "rule", ""},
		{"rule-break: intersection", "rule-break", "intersection"},
		{"rule-break: intersection; row-rule-break: none", "rule-break", ""},
		{"column-rule-inset: 10px", "column-rule-inset", "10px"},
		{"column-rule-inset: 10px 20px", "column-rule-inset", "10px 20px / 10px 20px"},
		{"row-rule-inset-cap: 5% 5%", "row-rule-inset-cap", "5%"},
		{"rule-inset: 10px 5px / 10px 5px", "rule-inset", "10px 5px / 10px 5px"},
		{"rule-inset-end: overlap-join", "rule-inset-end", "overlap-join"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, computedShorthand(t, c.style, c.name), c.style)
	}
}

func TestTheColoursOfAGapRulesRepeatAreComputed(t *testing.T) {
	value := computedShorthand(t, "column-rule-color: red, repeat(4, yellow, rgb(0, 0, 255))", "column-rule-color")

	assert.Equal(t, "#ff0000, repeat(4, #ffff00, #0000ff)", value)
}
