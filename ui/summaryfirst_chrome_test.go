//go:build chrome

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTabGoesToASummaryFirstAsChrome tabs through a details whose summary is
// written after a button, in Chrome and here.
func TestTabGoesToASummaryFirstAsChrome(t *testing.T) {
	page := func() *ui.Node {
		return html.Details(
			ui.Open(),
			html.Button(ui.ID("above"), ui.Text("Above")),
			html.Summary(ui.ID("head"), ui.Text("The old well")),
			html.Button(ui.ID("below"), ui.Text("Below")),
		)
	}

	d := usual.Document()
	d.Body().Append(html.Button(ui.ID("start"), ui.Text("Start")), page())
	srv, _ := uichrome.Serve(t, d, nil, 0)
	s := uichrome.Open(t, srv.URL, geom.V2(400, 300), 1)

	var chromes []string
	for range 4 {
		var id string
		s.Key("Tab", 0)
		s.Eval("document.activeElement.id", &id)
		chromes = append(chromes, id)
	}

	start := html.Button(ui.ID("start"), ui.Text("Start"))
	n := page()
	l := liveDoc(t, start, n)
	l.doc.Focus(start)
	l.frames(1)
	ours := []string{"start"}
	for range 3 {
		l.key(input.KeyTab)
		for _, c := range n.Children() {
			if l.doc.Focused(c) {
				id, _ := c.Attr("id")
				ours = append(ours, id)
			}
		}
	}

	assert.Equal(t, []string{"start", "head", "above", "below"}, chromes)
	assert.Equal(t, chromes, ours)
}
