package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

func TestOverlayIsNoneUnlessInTheTopLayer(t *testing.T) {
	author := ui.Div(ui.Style("overlay: auto"))
	plain := ui.Div()
	wrong := ui.Div(ui.Style("overlay: normal"))
	pop := ui.Div(ui.Attr("popover", "manual"), ui.Style("overlay: none"))
	d := ui.NewDocument()
	d.Body().Append(author, plain, wrong, pop)
	d.ShowPopover(pop, nil)
	d.Layout(geom.V2(800, 600))

	declared, _ := d.ComputedValue(author, "overlay")
	initial, _ := d.ComputedValue(plain, "overlay")
	invalid, _ := d.ComputedValue(wrong, "overlay")
	open, _ := d.ComputedValue(pop, "overlay")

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
