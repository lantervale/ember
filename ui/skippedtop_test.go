package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An element of the top layer shows over all, but not when what stands round it skips its
// contents: it is neither drawn nor under the pointer then, as in Chrome.
func TestWhatASkippedSubtreeHoldsIsNotInTheTopLayerShown(t *testing.T) {
	t.Parallel()
	const sheet = `
		body { margin: 0 }
		#round { width: 300px; height: 200px }
		.skipped { content-visibility: hidden }
		#top { position: fixed; inset: 0 auto auto 0; margin: 0; padding: 0; border: 0; width: 100px; height: 50px }
		#held { width: 100px; height: 50px }
	`

	for name, c := range map[string]struct {
		make func(args ...ui.Arg) *ui.Node
		show func(doc *ui.Document, n *ui.Node)
	}{
		"a modal dialog": {
			make: html.Dialog,
			show: func(doc *ui.Document, n *ui.Node) { doc.ShowModal(n) },
		},
		"a popover": {
			make: func(args ...ui.Arg) *ui.Node { return html.Div(append(args, ui.Attr("popover", ""))...) },
			show: func(doc *ui.Document, n *ui.Node) { doc.ShowPopover(n, nil) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			held := html.Div(ui.ID("held"))
			top := c.make(ui.ID("top"), held)
			round := html.Div(ui.ID("round"), top)
			doc := usual.Document(css.CSS(sheet))
			doc.Body().Append(round)
			c.show(doc, top)
			under := func() string {
				doc.Layout(geom.V2(300, 200))

				return doc.ElementAt(geom.V2(20, 20)).ID()
			}
			assert.Equal(t, "held", under())

			round.AddClass("skipped")
			assert.Equal(t, "round", under())

			round.RemoveClass("skipped")
			top.AddClass("skipped")
			assert.Equal(t, "top", under(), "it shows, and skips what it holds")
		})
	}
}
