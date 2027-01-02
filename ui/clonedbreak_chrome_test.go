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

// TestAClonedInlineStandsWhereChromesDoes has each span over several lines take the rectangles that
// Chrome gives it, in boxes of many widths as it breaks its lines without the room of the edges
// repeated at their ends.
func TestAClonedInlineStandsWhereChromesDoes(t *testing.T) {
	const words = "aaaa bbbb cccc dddd eeee"
	span := func(style, text string) *ui.Node {
		return html.Span(css.Style(clonedEdges+"clone; "+style), ui.Text(text))
	}
	floated := func() *ui.Node { return html.Div(css.Style("float: left; width: 60px; height: 50px")) }

	for name, build := range map[string]func() (string, []*ui.Node){
		"words":   func() (string, []*ui.Node) { return "", []*ui.Node{span("", words)} },
		"centred": func() (string, []*ui.Node) { return "text-align: center", []*ui.Node{span("", words)} },
		"justified": func() (string, []*ui.Node) {
			return "text-align: justify", []*ui.Node{span("", words)}
		},
		"from right to left": func() (string, []*ui.Node) { return "direction: rtl", []*ui.Node{span("", words)} },
		"broken anywhere": func() (string, []*ui.Node) {
			return "", []*ui.Node{span("overflow-wrap: anywhere", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")}
		},
		"after text and before it": func() (string, []*ui.Node) {
			return "", []*ui.Node{ui.Text("xx "), span("", words), ui.Text(" yy")}
		},
		"one in another": func() (string, []*ui.Node) {
			outer := html.Span(css.Style(clonedEdges+"clone"), ui.Text("aa "), span("", words), ui.Text(" ff"))

			return "", []*ui.Node{outer}
		},
		"one in a sliced one": func() (string, []*ui.Node) {
			outer := html.Span(css.Style(clonedEdges+"slice"), ui.Text("aa "), span("", words), ui.Text(" ff"))

			return "", []*ui.Node{outer}
		},
		"round a block": func() (string, []*ui.Node) {
			cut := html.Span(css.Style(clonedEdges+"clone"), ui.Text("aaaa"), html.Div(ui.Text("bb")), ui.Text("cccc"))

			return "", []*ui.Node{cut}
		},
		"beside a float": func() (string, []*ui.Node) { return "", []*ui.Node{floated(), span("", words)} },
	} {
		t.Run(name, func(t *testing.T) {
			for _, width := range []string{"100px", "130px", "153px", "200px", "230px", "min-content", "max-content"} {
				style, content := build()
				box := html.Div(css.Style("width: " + width + "; " + style))
				box.Append(content...)
				matchSpans(t, width, box)
			}
		})
	}
}

// matchSpans compares the rectangles of the spans of box with Chrome's.
func matchSpans(t *testing.T, width string, box *ui.Node) {
	t.Helper()
	d := usual.Document(css.CSS("body { margin: 0; font: 20px/40px monospace }"))
	d.Body().Append(box)
	size := geom.V2(500, 500)
	d.Layout(size)

	out, err := uichrome.Eval(d, size, `
return [...document.querySelectorAll("span")].map(span =>
	[...span.getClientRects()].map(r => ({X: r.x, Y: r.y, W: r.width, H: r.height})));`)
	require.NoError(t, err)
	var chromes [][]geom.Rect
	require.NoError(t, json.Unmarshal(out, &chromes))

	var spans []*ui.Node
	for n := range box.Descendants() {
		if n.TagName() == "span" {
			spans = append(spans, n)
		}
	}
	require.Len(t, spans, len(chromes))
	for i, want := range chromes {
		got := d.BoxRects(spans[i])
		if !assert.Len(t, got, len(want), "%s: ember %v, Chrome %v", width, got, want) {
			continue
		}
		for j := range want {
			assert.InDelta(t, want[j].X, got[j].X, 0.5, "%s, line %d: ember %v, Chrome %v", width, j, got, want)
			assert.InDelta(t, want[j].Y, got[j].Y, 0.5, "%s, line %d: ember %v, Chrome %v", width, j, got, want)
			assert.InDelta(t, want[j].W, got[j].W, 0.5, "%s, line %d: ember %v, Chrome %v", width, j, got, want)
			assert.InDelta(t, want[j].H, got[j].H, 0.5, "%s, line %d: ember %v, Chrome %v", width, j, got, want)
		}
	}
}
