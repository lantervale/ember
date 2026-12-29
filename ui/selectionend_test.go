package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestASelectionEndsWithTheLettersWhereNothingShownFollows selects a box from its first text to its
// last, drawn or not, as a page's script does. Its first line is
// selected a space past its letters where the selection goes on to something that shows, and to
// its letters alone where what follows is never drawn. Chrome 158 colours each so.
func TestASelectionEndsWithTheLettersWhereNothingShownFollows(t *testing.T) {
	hidden := func(text string) *ui.Node { return html.I(css.Style("display: none"), ui.Text(text)) }
	script := func() *ui.Node {
		n := dom.NewElement("script")
		n.Append(dom.NewText("run()"))

		return n
	}
	for _, c := range []struct {
		name   string
		holds  []*ui.Node
		goesOn bool
	}{
		{"nothing", nil, false},
		{"a hidden element", []*ui.Node{hidden("x")}, false},
		{"a hidden element without a text", []*ui.Node{hidden("")}, false},
		{"a script", []*ui.Node{script()}, false},
		{"a hidden paragraph", []*ui.Node{html.P(css.Style("display: none"), ui.Text("x"))}, false},
		{"a paragraph", []*ui.Node{html.P(ui.Text("y"))}, true},
		{"a hidden element, then a paragraph", []*ui.Node{hidden("x"), html.P(ui.Text("y"))}, true},
		{"a break, then a hidden element", []*ui.Node{html.Br(), hidden("x")}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := usual.Document(css.CSS(`body { font: 20px monospace; user-select: text; } p { margin: 0; }`))
			whole := html.Div(html.Span(ui.Text("two")))
			whole.Append(c.holds...)
			d.Body().Append(whole)
			d.Layout(geom.V2(300, 200))
			letters := d.BorderBox(whole.Children()[0])
			space := letters.W / 3 // a letter of a monospaced face

			var last *ui.Node
			for n := range whole.Descendants() {
				if n.IsText() {
					last = n
				}
			}
			require.NotNil(t, last)
			d.Select(ui.Position{Node: whole.Children()[0].Children()[0]}, ui.Position{Node: last, Offset: len(last.Text())})

			first := d.SelectionRects()[0]
			want := letters.W
			if c.goesOn {
				want += space
			}
			assert.InDelta(t, want, first.W, 0.05)
		})
	}
}
