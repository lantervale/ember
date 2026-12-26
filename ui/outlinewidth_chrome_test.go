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

// An outline's width computes as a border's does: a width under a pixel
// to one, a wider one down to whole pixels, as getComputedStyle reads it
// in Chrome (css-ui's outline-width-rounding).
func TestAnOutlineWidthComputesToChromesPixels(t *testing.T) {
	widths := []string{"0px", "0.1px", "0.25px", "0.5px", "0.9px", "1px", "1.25px", "1.5px", "2px", "2.75px",
		"2.99px", "3px"}
	d := usual.Document()
	nodes := make([]*ui.Node, len(widths))
	for i, w := range widths {
		nodes[i] = html.Div(css.Style("outline: solid " + w + " green"))
		d.Body().Append(nodes[i])
	}
	out, err := uichrome.Eval(d, geom.V2(400, 600),
		`return [...document.querySelectorAll("body > div")].map(d => getComputedStyle(d).outlineWidth)`)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(out, &want))
	d.Layout(geom.V2(400, 600))
	got := make([]string, len(nodes))
	for i, n := range nodes {
		got[i], _ = css.ComputedValue(d, n, "outline-width")
	}
	assert.Equal(t, want, got)
}
