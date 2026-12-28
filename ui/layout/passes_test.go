package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/layout"
)

// A box whose scrollbar comes or goes is laid out twice, which wrote and dropped much the
// same nodes: each is told once, and none both ways.
func TestAPageLaidOutTwiceTellsOfEachNodeOnce(t *testing.T) {
	d := usual.Document()
	box := html.Div(css.Style("height: 60px; overflow: auto"))
	lines := make([]*ui.Node, 8)
	for i := range lines {
		lines[i] = html.Div(html.Span(ui.Text("a line")))
		box.Append(lines[i])
	}
	d.Body().Append(box)
	size := geom.V2(400, 300)
	d.Layout(size)
	fs := fonts.Of(d)
	var kept layout.Retained
	first := layout.Layout(d.HTML(), size, fs, layout.Retain(&kept))
	toldOnce(t, first.Written)
	for _, line := range lines {
		assert.Contains(t, first.Written, line)
	}

	for _, line := range lines[1:] {
		box.Remove(line)
	}
	second := layout.Layout(d.HTML(), size, fs, layout.Retain(&kept))
	toldOnce(t, append(second.Written, second.Dropped...))
	for _, line := range lines[1:] {
		assert.Contains(t, second.Dropped, line)
	}
	assert.Zero(t, second.Of[box].Scrollbar.X, "its scrollbar is gone, so it was laid out twice")
}

func toldOnce(t *testing.T, nodes []*dom.Node) {
	t.Helper()
	seen := map[*dom.Node]bool{}
	for _, n := range nodes {
		assert.False(t, seen[n], "%s is told twice", n.TagName())
		seen[n] = true
	}
}
