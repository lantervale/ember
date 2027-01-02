package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// TestABackdropStandsOnItsDialog gives a modal dialog contents of each kind: paint looks for
// the ::backdrop among the boxes of the dialog itself.
func TestABackdropStandsOnItsDialog(t *testing.T) {
	left := func() Arg { return Div(Attr("style", "float: left")) }
	placed := func() Arg { return Div(Attr("style", "position: absolute")) }
	for name, held := range map[string][]Arg{
		"nothing":               nil,
		"a text":                {Text("text")},
		"a block":               {Div()},
		"a text and a block":    {Text("text"), Div()},
		"a block and a text":    {Div(), Text("text")},
		"a float and a text":    {left(), Text("text")},
		"a placed box, a block": {placed(), Div()},
		"a placed box, a text":  {placed(), Text("text"), Div()},
	} {
		t.Run(name, func(t *testing.T) {
			dialog := Dialog(held...)
			d := usualDocument()
			d.Body().Append(dialog)
			d.ShowModal(dialog)

			d.Layout(geom.V2(400, 300))

			backdrop := d.tree.Of[dom.Data(dialog).Backdrop()]
			require.NotNil(t, backdrop)
			assert.Same(t, d.tree.Of[dialog], backdrop.Parent)
			assert.InDelta(t, 400, backdrop.Size.X, 0.01)
		})
	}
}

// TestABackdropStandsOnAControlThatShowsNothingItHolds: what a meter and a progress hold is not drawn, and
// the page is covered under them all the same.
func TestABackdropStandsOnAControlThatShowsNothingItHolds(t *testing.T) {
	for name, tag := range map[string]dom.Tag{"meter": dom.Meter, "progress": dom.Progress} {
		t.Run(name, func(t *testing.T) {
			word := B(Text("half"))
			control := element(tag, Attr("popover", ""), word)
			d := usualDocument()
			d.Body().Append(control)
			d.ShowPopover(control, nil)

			d.Layout(geom.V2(400, 300))

			backdrop := d.tree.Of[dom.Data(control).Backdrop()]
			require.NotNil(t, backdrop)
			assert.Same(t, d.tree.Of[control], backdrop.Parent)
			assert.InDelta(t, 400, backdrop.Size.X, 0.01)
			assert.Nil(t, d.tree.Of[word])
		})
	}
}
