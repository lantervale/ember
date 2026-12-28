package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func laidOutBox(sheet string) geom.Rect {
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	rect, _ := d.BoxOf(box)

	return rect
}

func TestASizeMovesFromAKeywordToACalcSize(t *testing.T) {
	const page = "div { width: 200px; height: 50px }\n" +
		"div::before { display: block; content: ''; width: 23px; height: 100px }\n" +
		"body { height: 300px }\n"

	for _, c := range []struct {
		name, from, to string
		want           float32
	}{
		{"to a calc-size() of itself", "auto", "calc-size(auto, size * 2)", 175},
		{"to one of any size", "min-content", "calc-size(any, 50px)", 62.5},
		{"to one of a length", "fit-content", "calc-size(50px, size)", 62.5},
		{"from one of a length", "calc-size(50px, size)", "calc-size(min-content, size)", 87.5},
		{"to one of a percentage, no", "auto", "calc-size(50%, size)", 150},
		{"to one of another keyword, no", "max-content", "calc-size(stretch, size)", 300},
		{"stretch, worked through", "stretch", "calc-size(stretch, size * 2)", 525},
		{"to a plain length, not without interpolate-size", "auto", "50px", 50},
	} {
		keyframes := "@keyframes grows { from { height: " + c.from + " } to { height: " + c.to + " } }\n"

		box := laidOutBox(page + keyframes + "div { animation: grows 100s linear -75s }")

		assert.InDelta(t, c.want, box.H, 0.01, c.name)
	}
}

func TestALogicalSizeMovesFromAKeyword(t *testing.T) {
	const page = ":root { interpolate-size: allow-keywords } div { width: 100px; height: 50px }\n" +
		"div::before { display: block; content: ''; width: 125px; height: 75px }\n"

	block := "@keyframes shrinks { from { block-size: max-content } to { block-size: 25px } }\n" +
		"div { animation: shrinks 100s linear -60s }"
	inline := "@keyframes shrinks { from { inline-size: max-content } }\n" +
		"div { animation: shrinks 100s linear -60s }"

	assert.InDelta(t, 45, laidOutBox(page+block).H, 0.01)
	assert.InDelta(t, 110, laidOutBox(page+inline).W, 0.01)
}
