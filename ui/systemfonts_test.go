package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedFontPart(t *testing.T, sheet, property string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, property)

	return value
}

func TestASystemFontSetsTheFontLonghands(t *testing.T) {
	sheet := "div { font: italic small-caps 30px serif; font: Small-Caption }"

	assert.Equal(t, "11px", computedFontPart(t, sheet, "font-size"))
	assert.Equal(t, "system-ui", computedFontPart(t, sheet, "font-family"))
	assert.Equal(t, "normal", computedFontPart(t, sheet, "font-style"))
	assert.Equal(t, "normal", computedFontPart(t, sheet, "font-variant"))
}

func TestAComputedFontVariantSaysItsLonghandsThatAreNotNormal(t *testing.T) {
	sheet := "div { font-variant-caps: small-caps; font-variant-numeric: oldstyle-nums }"

	assert.Equal(t, "small-caps oldstyle-nums", computedFontPart(t, sheet, "font-variant"))
}
