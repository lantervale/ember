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

func TestAlignContentPlacesTheTextOfABlock(t *testing.T) {
	tests := map[string]struct {
		align string
		top   float32
	}{
		"nothing said":          {"normal", 0},
		"the start":             {"start", 0},
		"the middle":            {"center", 40},
		"the end":               {"end", 80},
		"stretched":             {"stretch", 0},
		"space between":         {"space-between", 0},
		"space around it":       {"space-around", 40},
		"space evenly each way": {"space-evenly", 40},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			word := html.Span(ui.Text("Gold"))
			block := html.Div(css.Style("height: 100px; line-height: 20px; align-content: "+tt.align), word)
			bare := html.Span(ui.Text("Gold"))
			plain := html.Div(css.Style("height: 100px; line-height: 20px"), bare)
			d := usual.Document()
			d.Body().Append(block, plain)
			d.Layout(geom.V2(200, 300))

			unaligned := d.BorderBox(bare).Y - d.BorderBox(plain).Y
			assert.InDelta(t, tt.top, d.BorderBox(word).Y-d.BorderBox(block).Y-unaligned, 0.51)
		})
	}
}

func TestAlignContentPlacesTheTextOfColumnsOnce(t *testing.T) {
	tests := map[string]float32{
		"normal": 0,
		"center": 40,
		"end":    80,
	}
	for align, top := range tests {
		t.Run(align, func(t *testing.T) {
			word := html.Span(ui.Text("Gold"))
			block := html.Div(css.Style("columns: 2; height: 100px; line-height: 20px; align-content: "+align), word)
			bare := html.Span(ui.Text("Gold"))
			plain := html.Div(css.Style("columns: 2; height: 100px; line-height: 20px"), bare)
			d := usual.Document()
			d.Body().Append(block, plain)
			d.Layout(geom.V2(200, 300))

			unaligned := d.BorderBox(bare).Y - d.BorderBox(plain).Y
			assert.InDelta(t, top, d.BorderBox(word).Y-d.BorderBox(block).Y-unaligned, 0.51)
		})
	}
}

func TestTextTallerThanItsBlockStartsAtItsTopUnlessUnsafe(t *testing.T) {
	tests := map[string]float32{
		"center":        0,
		"safe center":   0,
		"unsafe center": -15,
		"unsafe end":    -30,
	}
	for align, top := range tests {
		t.Run(align, func(t *testing.T) {
			word := html.Span(ui.Text("Gold"))
			block := html.Div(css.Style("height: 10px; line-height: 40px; align-content: "+align), word)
			bare := html.Span(ui.Text("Gold"))
			plain := html.Div(css.Style("height: 10px; line-height: 40px"), bare)
			d := usual.Document()
			d.Body().Append(plain, block)
			d.Layout(geom.V2(200, 300))

			unaligned := d.BorderBox(bare).Y - d.BorderBox(plain).Y
			assert.InDelta(t, top, d.BorderBox(word).Y-d.BorderBox(block).Y-unaligned, 0.51)
		})
	}
}
