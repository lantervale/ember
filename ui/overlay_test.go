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

func TestOverlayIsNoneUnlessInTheTopLayer(t *testing.T) {
	author := html.Div(css.Style("overlay: auto"))
	plain := html.Div()
	wrong := html.Div(css.Style("overlay: normal"))
	pop := html.Div(ui.Attr("popover", "manual"), css.Style("overlay: none"))
	d := usual.Document()
	d.Body().Append(author, plain, wrong, pop)
	d.ShowPopover(pop, nil)
	d.Layout(geom.V2(800, 600))

	declared, _ := css.ComputedValue(d, author, "overlay")
	initial, _ := css.ComputedValue(d, plain, "overlay")
	invalid, _ := css.ComputedValue(d, wrong, "overlay")
	open, _ := css.ComputedValue(d, pop, "overlay")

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
