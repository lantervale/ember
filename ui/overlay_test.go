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

func TestOverlayIsNoneUnlessInTheTopLayer(t *testing.T) {
	author := ui.Div(embercss.Style("overlay: auto"))
	plain := ui.Div()
	wrong := ui.Div(embercss.Style("overlay: normal"))
	pop := ui.Div(ui.Attr("popover", "manual"), embercss.Style("overlay: none"))
	d := usual.Document()
	d.Body().Append(author, plain, wrong, pop)
	d.ShowPopover(pop, nil)
	d.Layout(geom.V2(800, 600))

	declared, _ := embercss.ComputedValue(d, author, "overlay")
	initial, _ := embercss.ComputedValue(d, plain, "overlay")
	invalid, _ := embercss.ComputedValue(d, wrong, "overlay")
	open, _ := embercss.ComputedValue(d, pop, "overlay")

	assert.Equal(t, "none", declared, "the browser's overlay: none !important wins over a page's auto")
	assert.Equal(t, "none", initial)
	assert.Equal(t, "none", invalid)
	assert.Equal(t, "auto", open, "a popover open in the top layer is auto, whatever the page says")
}

func TestOverlayParsesNoneOrAuto(t *testing.T) {
	for decl, want := range map[string]string{
		"overlay: auto": "auto", "overlay: NONE": "none", "overlay: normal": "", "overlay: none auto": "",
		"overlay: 'auto'": "", "overlay: none, auto": "",
	} {
		ds, _ := css.ParseInline(decl)
		got := ""
		if len(ds) == 1 {
			got = css.SpecifiedOf(ds[0])
		}
		assert.Equal(t, want, got, decl)
	}
}
