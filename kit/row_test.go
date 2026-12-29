package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

func chip(w, h int) *ui.Node {
	return html.Div(css.Style("width: " + itoa(w) + "px; height: " + itoa(h) + "px"))
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	s := ""
	for ; v > 0; v /= 10 {
		s = string(rune('0'+v%10)) + s
	}
	return s
}

func laidOut(nodes ...*ui.Node) *ui.Document {
	d := usual.Document(kit.Theme())
	d.Body().Append(nodes...)
	d.Layout(geom.V2(400, 300))
	return d
}

func TestARowLinesItsChildrenUpFourPointsApart(t *testing.T) {
	a, b := chip(20, 10), chip(30, 20)
	row := kit.Row(a, b)
	d := laidOut(row)
	assert.Equal(t, d.BorderBox(a).X+20+4, d.BorderBox(b).X)
	assert.Equal(t, d.BorderBox(a).Y, d.BorderBox(b).Y)
	assert.Equal(t, float32(20), d.BorderBox(row).H)
	assert.Empty(t, d.Warnings())
}

func TestAColumnStacksItsChildren(t *testing.T) {
	a, b := chip(20, 10), chip(30, 20)
	col := kit.Column(a, b)
	laidOut(col)
	assert.Equal(t, dom.BorderBoxOf(a).Y+10+4, dom.BorderBoxOf(b).Y)
	assert.Equal(t, dom.BorderBoxOf(a).X, dom.BorderBoxOf(b).X)
}

func TestExpandTakesTheRoomLeft(t *testing.T) {
	a, grow := chip(20, 10), html.Div(ui.Class("kit-expand"))
	row := kit.Row(css.Style("width: 200px"), kit.Gap(0), a, grow)
	laidOut(row)
	assert.Equal(t, float32(180), dom.BorderBoxOf(grow).W)
}

func TestJustifyAndAlignPlaceTheChildren(t *testing.T) {
	a, b := chip(20, 10), chip(20, 30)
	row := kit.Row(ui.Class("kit-justify-between", "kit-align-center"), css.Style("width: 200px"), a, b)
	laidOut(row)
	assert.Equal(t, dom.BorderBoxOf(row).X+180, dom.BorderBoxOf(b).X)
	assert.Equal(t, dom.BorderBoxOf(row).Y+10, dom.BorderBoxOf(a).Y, "centred across the 30-point row")
}

func TestGapAndPaddingAddUp(t *testing.T) {
	a, b := chip(20, 10), chip(20, 10)
	row := kit.Row(kit.Gap(12), kit.Padding(6), a, b)
	laidOut(row)
	assert.Equal(t, dom.BorderBoxOf(row).X+6, dom.BorderBoxOf(a).X)
	assert.Equal(t, dom.BorderBoxOf(a).X+20+12, dom.BorderBoxOf(b).X)
	assert.Equal(t, float32(22), dom.BorderBoxOf(row).H)
}

func TestToolbarBodyAndFooterPad(t *testing.T) {
	for class, pad := range map[string]float32{"kit-toolbar": 8, "kit-body": 16, "kit-footer": 12} {
		a := chip(20, 10)
		row := kit.Row(ui.Class(class), a)
		laidOut(row)
		assert.Equal(t, dom.BorderBoxOf(row).X+pad, dom.BorderBoxOf(a).X, class)
	}
}
