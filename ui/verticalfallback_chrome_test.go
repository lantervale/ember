//go:build chrome

package ui_test

import (
	"encoding/json"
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

// TestVerticalTextBreaksAtTheMaxHeightOfItsParentAsInChrome has vertical text longer
// than the window is high in two boxes, each with a height, a bound or nothing that says how
// high it is.
func TestVerticalTextBreaksAtTheMaxHeightOfItsParentAsInChrome(t *testing.T) {
	heights := []string{
		"",
		"height: 100px",
		"height: 300px",
		"max-height: 100px",
		"max-height: 300px",
		"min-height: 100px",
		"min-height: 300px",
		"max-height: 100px; padding: 12px 0; box-sizing: border-box",
		"height: 300px; padding: 12px 0; box-sizing: border-box",
		"max-height: 100px; overflow: auto; scrollbar-width: none",
	}
	for _, kind := range []string{"display: block", "float: left"} {
		t.Run(kind, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				section { display: flow-root; height: 700px; }
				p { ` + kind + `; margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
			`))
			for _, outer := range heights {
				for _, inner := range heights {
					text := html.P(html.Span(ui.Text("words that go on for so long that nothing holds them")))
					boxes := html.Div(css.Style(outer), html.Div(css.Style(inner), text))
					d.Body().Append(html.Section(boxes))
				}
			}

			uichrome.Match(t, d, geom.V2(600, 200))
		})
	}
}

// TestVerticalTextAmongWordsAndBlocksInAMaxHeightAsInChrome has vertical text of each kind in
// a block of a max-height: alone, after words, beside a block, and in an inline element, where
// Chrome may have an anonymous block between the two. Only the text's own size is compared: an
// inline element cut by a block has another box in Chrome.
func TestVerticalTextAmongWordsAndBlocksInAMaxHeightAsInChrome(t *testing.T) {
	arrange := map[string]func(text *ui.Node) []ui.Arg{
		"alone":            func(text *ui.Node) []ui.Arg { return []ui.Arg{text} },
		"after words":      func(text *ui.Node) []ui.Arg { return []ui.Arg{ui.Text("x "), text} },
		"before a block":   func(text *ui.Node) []ui.Arg { return []ui.Arg{text, html.Div(ui.Text("y"))} },
		"between the two":  func(text *ui.Node) []ui.Arg { return []ui.Arg{ui.Text("x "), text, html.Div(ui.Text("y"))} },
		"in a span":        func(text *ui.Node) []ui.Arg { return []ui.Arg{html.Span(text)} },
		"in a span's text": func(text *ui.Node) []ui.Arg { return []ui.Arg{html.Span(ui.Text("x "), text, ui.Text(" y"))} },
		"in no box":        func(text *ui.Node) []ui.Arg { return []ui.Arg{html.Div(css.Style("display: contents"), text)} },
	}
	kinds := []string{"display: block", "float: left", "display: inline-block", "position: absolute"}
	for name, inside := range arrange {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; font: 16px/20px Go; }
				section { display: flow-root; height: 400px; }
				section > div { max-height: 90px; }
				p { margin: 0; writing-mode: vertical-rl; }
			`))
			var texts []*ui.Node
			for _, kind := range kinds {
				text := html.P(css.Style(kind), html.Span(ui.Text("words that go on for so long that nothing holds them")))
				texts = append(texts, text)
				d.Body().Append(html.Section(html.Div(inside(text)...)))
			}
			window := geom.V2(600, 200)
			d.Layout(window)

			found, err := uichrome.Eval(d, window, `return [...document.querySelectorAll("p")].map(text => {
				const box = text.getBoundingClientRect();
				return [box.width, box.height];
			})`)
			require.NoError(t, err)
			var sizes [][2]float32
			require.NoError(t, json.Unmarshal(found, &sizes))
			require.Len(t, sizes, len(texts))

			for i, text := range texts {
				box := d.BorderBox(text)

				assert.InDelta(t, sizes[i][0], box.W, uichrome.Tolerance, kinds[i])
				assert.InDelta(t, sizes[i][1], box.H, uichrome.Tolerance, kinds[i])
			}
		})
	}
}
