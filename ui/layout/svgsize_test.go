package layout_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnSvgKeepsTheSizeOfItsAttributes sets svg elements of 120 by 60 under rules that leave them a
// side, or both, to find: from the attributes, as in Chrome.
func TestAnSvgKeepsTheSizeOfItsAttributes(t *testing.T) {
	for _, c := range []struct {
		rule          string
		width, height float64
	}{
		{"height: auto", 120, 60},
		{"width: auto; height: auto", 120, 60},
		{"max-width: 100%; height: auto", 90, 45},
		{"width: 60px; height: auto", 60, 30},
	} {
		d := usual.Document()
		picture := html.Svg("", ui.Attr("width", "120"), ui.Attr("height", "60"), css.Style(c.rule))
		d.Body().Append(html.Div(css.Style("width: 90px"), picture))

		d.Layout(geom.V2(400, 300))

		assert.InDelta(t, c.width, d.BorderBox(picture).W, 0.01, c.rule)
		assert.InDelta(t, c.height, d.BorderBox(picture).H, 0.01, c.rule)
	}
}

// TestAnSvgFollowsItsAttributesUnderARuleThatHidesThem changes the width that no rule reads any
// more: the box follows it.
func TestAnSvgFollowsItsAttributesUnderARuleThatHidesThem(t *testing.T) {
	d := usual.Document()
	picture := html.Svg("", ui.Attr("width", "5em"), ui.Attr("height", "60"), css.Style("width: auto; height: auto"))
	d.Body().Append(html.Div(css.Style("font-size: 10px"), picture))
	d.Layout(geom.V2(400, 300))
	assert.InDelta(t, 50, d.BorderBox(picture).W, 0.01)

	picture.SetAttr("width", "80")
	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 80, d.BorderBox(picture).W, 0.01)
}

func TestAnSvgFollowsItsFontUnderARuleThatHidesItsAttributes(t *testing.T) {
	d := usual.Document()
	picture := html.Svg("", ui.Attr("width", "5em"), ui.Attr("height", "60"), css.Style("width: auto; height: auto"))
	above := html.Div(css.Style("font-size: 10px"), picture)
	d.Body().Append(above)
	d.Layout(geom.V2(400, 300))

	css.SetStyle(above, "font-size: 20px")
	d.Layout(geom.V2(400, 300))

	assert.InDelta(t, 100, d.BorderBox(picture).W, 0.01)
}
