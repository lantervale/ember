//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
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

// A CSS-wide keyword that a value comes to on the element, through a var(), rolls the
// cascade back as one written plainly.
func TestAKeywordReachedThroughAVariableRollsBackAsInChrome(t *testing.T) {
	forms := []string{
		"%s", "var(--empty) %s", "var(--none, %s)", "var(--none, var(--empty) %s)", "--given(%s)", "--of-%s()",
	}
	keywords := []string{"initial", "inherit", "unset", "revert", "revert-layer"}
	properties := []struct{ name, read, under, over string }{
		{"--x", "--x", "lower", "upper"},
		{"--sized", "--sized", "3px", "4px"},
		{"text-indent", "text-indent", "3px", "4px"},
		{"margin-left", "margin-left", "3px", "4px"},
		{"margin", "margin-left", "3px", "4px"},
		{"background", "background-color", "rgb(1, 2, 3)", "rgb(4, 5, 6)"},
		{"display", "display", "flex", "grid"},
		{"color", "color", "rgb(1, 2, 3)", "rgb(4, 5, 6)"},
		{"font-size", "font-size", "21px", "22px"},
		{"border-top-left-radius", "border-top-left-radius", "3px", "4px"},
	}
	// how the value stands over the others: %[1]s is the property, %[2]s the value under,
	// %[3]s the value over it, %[4]s what is asked.
	places := []string{
		"@layer a { #ID { %[1]s: %[2]s } } @layer b { #ID { %[1]s: %[4]s } }",
		"@layer a { #ID { %[1]s: %[2]s } } @layer b { #ID { %[1]s: %[3]s } #ID { %[1]s: %[4]s } }",
		"@layer a { #ID { %[1]s: %[2]s } } #ID { %[1]s: %[4]s }",
		"@layer a { #ID { %[1]s: %[2]s } } @layer b { #ID { %[1]s: var(--empty) revert-layer } } #ID { %[1]s: %[4]s }",
		"@layer a { #ID { %[1]s: %[4]s !important } } @layer b { #ID { %[1]s: %[2]s !important } } #ID { %[1]s: %[3]s }",
		"@layer a { #ID { %[1]s: %[2]s } } @layer b { #ID { %[1]s: %[4]s !important } } #ID { %[1]s: %[3]s }",
		"@layer a { #ID { %[1]s: %[2]s } } @layer b { #ID { %[1]s: %[3]s } } #ID { %[1]s: %[4]s !important }",
		"#ID { %[1]s: %[2]s } #ID { %[1]s: %[4]s }",
	}

	sheet := `
		@property --sized { syntax: "<length>"; inherits: false; initial-value: 1px; }
		@function --given(--word) { result: var(--word); }
		@function --of-initial() { result: initial; }
		@function --of-inherit() { result: inherit; }
		@function --of-unset() { result: unset; }
		@function --of-revert() { result: revert; }
		@function --of-revert-layer() { result: revert-layer; }
		body { --empty: ; --x: outer; text-indent: 9px; color: rgb(7, 8, 9); font-size: 19px; }
	`
	var asked [][2]string
	var said []string
	var nodes []*ui.Node
	for _, property := range properties {
		for _, place := range places {
			for _, form := range forms {
				for _, keyword := range keywords {
					id := fmt.Sprint("e", len(nodes))
					rule := fmt.Sprintf(place, property.name, property.under, property.over, fmt.Sprintf(form, keyword))
					sheet += strings.ReplaceAll(rule, "ID", id) + "\n"
					nodes = append(nodes, html.P(ui.ID(id)))
					asked, said = append(asked, [2]string{id, property.read}), append(said, rule)
				}
			}
		}
	}
	d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	for _, n := range nodes {
		d.Body().Append(n)
	}

	size := geom.V2(500, 3000)
	list, err := json.Marshal(asked)
	require.NoError(t, err)
	found, err := uichrome.Eval(d, size, fmt.Sprintf(
		`return %s.map(([id, name]) => getComputedStyle(document.getElementById(id)).getPropertyValue(name))`, list))
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, n := range nodes {
		got, _ := css.ComputedValue(d, n, asked[i][1])
		assert.Equal(t, want[i], inChromesColours(got), "%s: %s", asked[i][1], said[i])
	}
}

// inChromesColours is value, a colour in hexadecimal written as Chrome's
// getComputedStyle writes one.
func inChromesColours(value string) string {
	var red, green, blue, alpha uint8
	if read, _ := fmt.Sscanf(value, "#%02x%02x%02x%02x", &red, &green, &blue, &alpha); read == 4 {
		return fmt.Sprintf("rgba(%d, %d, %d, %g)", red, green, blue, float64(alpha)/255)
	}
	if read, _ := fmt.Sscanf(value, "#%02x%02x%02x", &red, &green, &blue); read == 3 {
		return fmt.Sprintf("rgb(%d, %d, %d)", red, green, blue)
	}

	return value
}
