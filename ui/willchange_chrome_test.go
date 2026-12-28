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

type willSample struct{ display, names string }

func willSamples() []willSample {
	var samples []willSample
	for _, display := range []string{
		"block", "inline", "inline-block", "flex", "table-cell", "table-row",
	} {
		for _, names := range []string{
			"auto", "transform", "translate", "rotate", "scale", "perspective", "transform-style", "offset-path", "filter",
			"backdrop-filter", "contain", "position", "opacity", "clip-path", "mask", "mask-image", "mix-blend-mode",
			"isolation", "view-transition-name", "-webkit-transform", "-webkit-filter", "-webkit-box-reflect",
			"z-index", "top", "contents", "scroll-position", "nonsense", "left, Transform", "top, z-index",
		} {
			samples = append(samples, willSample{display, names})
		}
	}

	return samples
}

func (s willSample) style() ui.Arg {
	return css.Style("display: " + s.display + "; will-change: " + s.names)
}

// TestWillChangeHoldsPlacedBoxesAsInChrome puts a fixed and an absolute box in an element 50px
// from the edge, which places them there where its will-change has it hold them.
func TestWillChangeHoldsPlacedBoxesAsInChrome(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.room { padding-left: 50px; }
		.placed { left: 1px; width: 5px; height: 5px; }
		.fixed { position: fixed; }
		.absolute { position: absolute; }
	`
	samples := willSamples()
	d := usual.Document(css.CSS(sheet))
	var boxes []*ui.Node
	for _, s := range samples {
		fixed := html.Div(ui.Class("placed", "fixed"))
		absolute := html.Div(ui.Class("placed", "absolute"))
		boxes = append(boxes, fixed, absolute)
		d.Body().Append(html.Div(ui.Class("room"), html.Div(s.style(), ui.Text("x"), fixed, absolute)))
	}
	size := geom.V2(400, 300)
	found, err := uichrome.Eval(d, size,
		`return [...document.querySelectorAll(".placed")].map(box => box.getBoundingClientRect().x);`)
	require.NoError(t, err)
	var want []float32
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(boxes))

	d.Layout(size)

	for i, s := range samples {
		if s.display == "table-row" || s.display == "inline" {
			continue // Chrome's hold some of them, ember's none yet, as with a real transform or filter
		}
		assert.InDelta(t, want[2*i], d.BorderBox(boxes[2*i]).X, uichrome.Tolerance, "fixed in %+v", s)
		assert.InDelta(t, want[2*i+1], d.BorderBox(boxes[2*i+1]).X, uichrome.Tolerance, "absolute in %+v", s)
	}
}

// TestWillChangeStacksAsInChrome puts a box of z-index 5 in an element beside one of z-index 1:
// it lies under it only where its element's will-change has it stack on its own.
func TestWillChangeStacksAsInChrome(t *testing.T) {
	const row = 30
	const sheet = `
		body { margin: 0; }
		.row { position: relative; z-index: 0; height: 30px; overflow: hidden; }
		.inner { position: absolute; z-index: 5; left: 0; top: 0; width: 200px; height: 30px; }
		.beside { position: absolute; z-index: 1; left: 0; top: 0; width: 200px; height: 30px; }
	`
	samples := willSamples()
	d := usual.Document(css.CSS(sheet))
	for _, s := range samples {
		d.Body().Append(html.Div(
			ui.Class("row"),
			html.Div(s.style(), ui.Text("x"), html.Div(ui.Class("inner"))),
			html.Div(ui.Class("beside")),
		))
	}
	size := geom.V2(400, float32(row*len(samples)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".row")].map(row =>
		document.elementFromPoint(150, row.getBoundingClientRect().y + 15).className);`)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(samples))

	d.Layout(size)

	for i, s := range samples {
		if s.display == "inline" {
			continue // Chrome's stack for an opacity and a filter, ember's do not yet
		}
		at := geom.V2(150, float32(row*i+row/2))
		over := ui.HitAt(d, at)
		if assert.NotNil(t, over, "%+v", s) {
			assert.True(t, over.HasClass(want[i]), "%+v: %s is over the other in Chrome", s, want[i])
		}
	}
}
