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
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestSelectorsCountScripts puts scripts before, between and after the parts of a family,
// each selector giving its subject a width of its own, and asks for the style of a script.
func TestSelectorsCountScripts(t *testing.T) {
	const sheet = `
		.family { width: 400px; color: rgb(255 0 0); }
		.part { width: 100px; height: 4px; }
		.nth .part:nth-child(2) { width: 110px; }
		.nth-last .part:nth-last-child(2) { width: 120px; }
		.first .part:first-child { width: 130px; }
		.last .part:last-child { width: 140px; }
		.only .part:only-child { width: 150px; }
		.of-type .part:nth-of-type(2) { width: 160px; }
		.next script + .part { width: 170px; }
		.after script.on ~ .part { width: 180px; }
		.beside .part + .part { width: 190px; }
		.has:has(script.on) .part { width: 200px; }
		.before .part:has(+ script) { width: 210px; }
		.empty:empty { width: 220px; height: 4px; }
		.of .part:nth-child(1 of .part) { width: 230px; }
		script { width: 33px; }
	`
	selectors := []string{
		"nth", "nth-last", "first", "last", "only", "of-type", "next", "after", "beside", "has", "before", "empty", "of",
	}
	shapes := []string{"p", "sp", "ps", "spp", "psp", "pps", "Sp", "pSp", "sSpp", "s", "", "psSp"}

	d := usual.Document(css.CSS(sheet))
	var names []string
	var asked []*ui.Node
	for _, selector := range selectors {
		for _, shape := range shapes {
			family := html.Div(ui.Class("family", selector))
			names, asked = append(names, selector+" "+shape), append(asked, family)
			for i, kind := range shape {
				made := html.Div(ui.Class("part"))
				switch kind {
				case 's':
					made = ui.Element("script", ui.Text("run()"))
				case 'S':
					made = ui.Element("script", ui.Class("on"))
				}
				family.Append(made)
				names, asked = append(names, fmt.Sprintf("%s %s, %d", selector, shape, i)), append(asked, made)
			}
			d.Body().Append(family)
		}
	}
	size := geom.V2(600, 4000)
	found, err := uichrome.Eval(d, size, `
		const of = n => {
			const at = n.getBoundingClientRect(), style = getComputedStyle(n);
			return [at.x, at.y, at.width, at.height, style.display, style.width].join(" ");
		};
		return [...document.querySelectorAll(".family, .part, .family > script")].map(of);`)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	require.Len(t, want, len(asked))
	for i, n := range asked {
		at := d.BorderBox(n)
		display, _ := css.ComputedValue(d, n, "display")
		width, _ := css.ComputedValue(d, n, "width")
		got := fmt.Sprint(at.X, " ", at.Y, " ", at.W, " ", at.H, " ", display, " ", width)
		assert.Equal(t, want[i], got, names[i])
	}
}
