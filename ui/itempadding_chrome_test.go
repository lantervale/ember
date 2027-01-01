//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestPaddingInPercentOfAnItemAsInChrome has an item with a padding in percent beside one with
// more words than there is room for, in each kind of flex box and in a grid, of the width of
// their container and of their content.
func TestPaddingInPercentOfAnItemAsInChrome(t *testing.T) {
	containers := []string{
		"display: flex",
		"display: flex; flex-wrap: wrap",
		"display: flex; flex-direction: row-reverse; padding: 7px",
		"display: flex; width: fit-content",
		"display: inline-flex",
		"display: flex; flex-direction: column; height: 200px",
		"display: inline-flex; flex-direction: column",
		"display: grid; grid-template-columns: auto auto",
	}
	paddings := []string{"10%", "0 10%", "10% 0", "0 calc(5% + 3px)", "0 calc(5% - 8px)"}
	items := []string{
		"",
		"display: flex",
		"display: grid",
		"flex-shrink: 0",
		"flex: 1",
		"overflow: hidden",
		"box-sizing: border-box; width: 120px",
		"min-width: 0; flex-basis: 30px",
	}
	for _, container := range containers {
		t.Run(container, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { display: flow-root; width: 400px; height: 300px; }
				section > div { ` + container + `; }
			`))
			for _, padding := range paddings {
				for _, item := range items {
					padded := html.Article(css.Style("padding: "+padding+"; "+item), html.Span(ui.Text("some words")))
					beside := html.Article(html.Span(ui.Text("that wrap or not in a row too narrow for both of them")))
					d.Body().Append(html.Section(html.Div(padded, beside)))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}

// TestTablesInARowAsInChrome has tables with a width of their own as the items of a row, which
// shrink to their content and no further.
func TestTablesInARowAsInChrome(t *testing.T) {
	rows := []string{
		"display: flex",
		"display: flex; flex-wrap: wrap",
		"display: inline-flex",
		"display: grid; grid-template-columns: auto auto auto",
	}
	widths := []string{"width: 100%", "width: 50%", "width: 10%", "padding: 0 10%"}
	flexes := []string{"0 0 auto", "0 1 auto", "1 1 auto", "0 1 100px", "1 1 0"}
	for _, row := range rows {
		t.Run(row, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { display: flow-root; width: 180px; }
				section > div { ` + row + `; }
				article { display: table; }
			`))
			for _, width := range widths {
				for _, flex := range flexes {
					line := html.Div()
					for _, text := range []string{"ab cd", "ab", "abc"} {
						line.Append(html.Article(css.Style("flex: "+flex+"; "+width), ui.Text(text)))
					}
					d.Body().Append(html.Section(line))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}
