//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const hiddenMenuSheet = `
	body { margin: 0; font: 16px/20px sans-serif; color: rgb(10, 20, 30); --gap: 3px; }
	.menu { display: none; font-size: 20px; --gap: 7px; }
	.bar { display: flex; color: rgb(200, 0, 0); padding-top: 1em; }
	.bar > span { margin-left: var(--gap); width: 50%; }
	.bar:has(.on) .last { background-color: rgb(0, 0, 200); }
	.menu li:nth-child(2) { font-weight: 700; line-height: 30px; }
	.wide { width: 10vw; height: 2rem; }
	.gone { display: none; }
`

// inHex is value, a computed value of Chrome's, with a colour written as ember writes it.
func inHex(value string) string {
	if value == "rgba(0, 0, 0, 0)" {
		return "#00000000"
	}
	var red, green, blue int
	if _, err := fmt.Sscanf(value, "rgb(%d, %d, %d)", &red, &green, &blue); err != nil {
		return value
	}

	return fmt.Sprintf("#%02x%02x%02x", red, green, blue)
}

// TestAStyleReadInAHiddenPartIsChromes reads what stands in a closed menu, where ember keeps
// no style, as getComputedStyle does.
func TestAStyleReadInAHiddenPartIsChromes(t *testing.T) {
	bar := html.Div(
		ui.Class("bar"),
		html.Span(ui.Class("on"), ui.Text("one")),
		html.Span(ui.Class("last"), html.B(ui.Text("two"))),
	)
	list := html.Ul(
		html.Li(ui.Text("a")),
		html.Li(html.Em(ui.Text("b"))),
		html.Li(ui.Class("gone"), html.I(ui.Text("c"))),
	)
	menu := html.Div(ui.Class("menu"), bar, list, html.P(ui.Class("wide")))
	d := usual.Document(css.CSS(hiddenMenuSheet))
	d.Body().Append(menu)

	names := []string{
		"display", "color", "background-color", "font-size", "font-weight", "font-style", "line-height",
		"margin-left", "margin-top", "padding-top", "padding-left", "width", "height", "list-style-type", "--gap",
	}
	script, err := json.Marshal(names)
	require.NoError(t, err)
	size := geom.V2(600, 400)
	out, err := uichrome.Eval(d, size, `const names = `+string(script)+`;
		return [...document.querySelectorAll(".menu, .menu *")].map(e => {
			const read = getComputedStyle(e);
			return names.map(name => read.getPropertyValue(name));
		})`)
	require.NoError(t, err)
	var want [][]string
	require.NoError(t, json.Unmarshal(out, &want))

	d.Layout(size)
	var hidden []*ui.Node
	dom.Walk(menu, func(n *ui.Node) bool {
		if !n.IsText() {
			hidden = append(hidden, n)
		}

		return true
	})
	require.Len(t, want, len(hidden))
	for i, n := range hidden {
		for j, name := range names {
			got, _ := css.ComputedValue(d, n, name)
			assert.Equal(t, inHex(want[i][j]), got, "%s of %s %d", name, n.TagName(), i)
		}
	}
}
