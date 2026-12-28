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

// TestAPositionedElementInAVerticalLineIsAlignedOnItsStaticPlace is the same on lines that
// run down or up, for elements of another direction or writing mode too.
func TestAPositionedElementInAVerticalLineIsAlignedOnItsStaticPlace(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { position: relative; width: 200px; height: 90px; margin-left: 100px; }
		.tip { position: absolute; width: 20px; height: 10px; }
		.inline { display: inline; }
		.backwards { direction: rtl; }
		.across { writing-mode: horizontal-tb; }
		.rl, .rtl-rl { writing-mode: vertical-rl; }
		.lr, .rtl-lr { writing-mode: vertical-lr; }
		.up { writing-mode: sideways-lr; }
	`
	holdsStaticPlaces(t, sheet, staticPlaces{
		lines:    []string{"rl", "lr", "rtl-rl", "rtl-lr", "up"},
		elements: []string{"tip", "tip inline", "tip backwards", "tip across"},
		styles: []string{
			"", "justify-self: center", "justify-self: end", "justify-self: left", "justify-self: right",
			"justify-self: self-start", "justify-self: self-end",
			"align-self: center", "align-self: end", "align-self: self-start", "align-self: self-end",
		},
		orders: []string{"text tip", "tip text", "text tip text"},
	})
}

// staticPlaces are the lines, the elements in them, their styles and what stands beside them,
// each with each.
type staticPlaces struct{ lines, elements, styles, orders []string }

// TestAPositionedElementInALineIsAlignedOnItsStaticPlace gives an element without insets, at
// the start of a line or among its texts, each self-alignment.
func TestAPositionedElementInALineIsAlignedOnItsStaticPlace(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { position: relative; width: 200px; height: 90px; margin-left: 100px; }
		.tall { line-height: 40px; }
		.placing { position: relative; }
		.tip { position: absolute; width: 20px; height: 10px; }
		.inline { display: inline; }
	`
	styles := []string{
		"", "justify-self: center", "justify-self: end", "justify-self: safe end", "justify-self: left",
		"justify-self: right", "justify-self: self-start", "justify-self: self-end", "justify-self: stretch",
		"justify-self: anchor-center", "justify-self: end; margin: 3px", "justify-self: end; width: auto",
		"align-self: center", "align-self: end", "align-self: start",
		"align-self: stretch", "align-self: self-end", "align-self: end; height: 50px",
		"align-self: safe end; height: 50px", "align-self: end; margin: 3px", "align-self: end; height: auto",
	}
	// in placing, the words after it are in a relative inline element
	orders := []string{"text tip", "tip text", "text tip text", "text placing text tip text", "text tip block"}

	holdsStaticPlaces(t, sheet, staticPlaces{
		lines:    []string{"ltr", "rtl", "tall"},
		elements: []string{"tip", "tip inline"},
		styles:   styles,
		orders:   orders,
	})
}

// holdsStaticPlaces holds the place of each element of places, in a page of sheet, to Chrome's.
func holdsStaticPlaces(t *testing.T, sheet string, places staticPlaces) {
	t.Helper()
	d := usual.Document(css.CSS(sheet))
	var names []string
	var pages, tips []*ui.Node
	add := func(line, class, order, style string) {
		tip := html.Div(ui.Attr("class", class), css.Style(style), ui.Text("w"))
		page := html.Div(ui.Attr("class", "page "+line))
		into := page
		for kind := range strings.FieldsSeq(order) {
			switch kind {
			case "text":
				into.Append(html.Span(ui.Text("aa ")))
			case "tip":
				into.Append(tip)
			case "placing":
				into = html.Span(ui.Class("placing"))
				page.Append(into)
			case "block":
				into.Append(html.Div(ui.Text("dd")))
			}
		}
		if strings.HasPrefix(line, "rtl") {
			page.SetAttr("dir", "rtl")
		}
		d.Body().Append(page)
		names = append(names, strings.Join([]string{line, class, order, style}, " | "))
		pages, tips = append(pages, page), append(tips, tip)
	}
	for _, style := range places.styles {
		for _, class := range places.elements {
			for _, line := range places.lines {
				for _, order := range places.orders {
					add(line, class, order, style)
				}
			}
		}
	}
	size := geom.V2(500, 90*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect(), at = page.querySelector(".tip").getBoundingClientRect();
		return [at.x - from.x, at.y - from.y];
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		from, at := d.BorderBox(page), d.BorderBox(tips[i])
		assert.InDeltaSlice(t, want[i], []float32{at.X - from.X, at.Y - from.Y}, 0.6, names[i])
	}
}
