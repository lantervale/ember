package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

func TestPositionVisibilityTakesChromesKeywordsInItsOrder(t *testing.T) {
	for decl, want := range map[string]string{
		"":                         "anchor-visible",
		"always":                   "always",
		"anchor-valid":             "anchor-valid",
		"no-overflow anchor-valid": "anchor-valid no-overflow",
		"no-overflow anchor-visible anchor-valid": "anchor-valid anchor-visible no-overflow",
		"anchors-visible":                         "anchor-visible",
		"always anchor-valid":                     "anchor-visible",
		"anchor-valid no-overflow anchor-valid":   "anchor-visible",
	} {
		n := ui.Div(embercss.Style("position: absolute; position-visibility: " + decl))
		d := usual.Document()
		d.Body().Append(n)
		d.Layout(geom.V2(800, 600))
		got, _ := embercss.ComputedValue(d, n, "position-visibility")
		assert.Equal(t, want, got, decl)
	}
}

func TestPositionVisibilityIsSpecifiedInItsOrder(t *testing.T) {
	ds, _ := css.ParseInline("position-visibility: no-overflow anchor-visible anchor-valid")
	if assert.Len(t, ds, 1) {
		assert.Equal(t, "anchor-valid anchor-visible no-overflow", css.SpecifiedOf(ds[0]))
	}
}
