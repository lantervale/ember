package kit_test

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
)

func TestAColorRectFillsItsBox(t *testing.T) {
	d := usual.Document(kit.Theme(), css.Stylesheet(fstest.MapFS{"t.css": {Data: []byte(".swatch { flex: 1 }")}}, "t.css"))
	r := kit.ColorRect(style.Hex("#ffce76"), ui.Class("swatch"))
	d.Body().Append(html.Div(css.Style("width: 40px; height: 20px; display: flex"), r))
	d.Layout(geom.V2(200, 100))
	assert.Empty(t, d.Warnings())
	assert.Equal(t, float32(40), d.BorderBox(r).W)
	assert.Equal(t, float32(20), d.BorderBox(r).H, "stretched by its flex parent")
	assert.Equal(t, []string{"kit-color-rect", "swatch"}, r.Classes())
}

func TestANinePatchKeepsItsMarginsAndHoldsItsChildrenInside(t *testing.T) {
	files := fstest.MapFS{"t.css": {Data: []byte(".narrow { width: 0 }")}}
	panel, err := os.ReadFile("../examples/26-nine-patch/panel.png")
	if err != nil {
		t.Fatal(err)
	}
	files["panel.png"] = &fstest.MapFile{Data: panel}
	d := usual.Document(kit.Theme(), css.Stylesheet(files, "t.css"))
	child := kit.Label("inside")
	p := kit.NinePatch("panel.png", 8, 6, 10, 4, child)
	empty := kit.NinePatch("panel.png", 8, 8, 8, 8, ui.Class("narrow"))
	d.Body().Append(html.Div(css.Style("width: 120px"), p), html.Div(empty))
	d.Layout(geom.V2(200, 100))
	assert.Equal(t, float32(8), d.BorderBox(child).X-d.BorderBox(p).X, "left margin")
	assert.Equal(t, float32(6), d.BorderBox(child).Y-d.BorderBox(p).Y, "top margin")
	assert.Equal(t, float32(120), d.BorderBox(p).W)
	assert.Equal(t, 6+d.BorderBox(child).H+4, d.BorderBox(p).H, "its child and the top and bottom margins")
	assert.Equal(t, float32(16), d.BorderBox(empty).H, "never smaller than its margins")
	assert.Equal(t, float32(16), d.BorderBox(empty).W)
	assert.Empty(t, d.Warnings(), "the image is found")
}

func TestAnImageIsAsLargeAsItsPictureUnlessStretched(t *testing.T) {
	panel, err := os.ReadFile("../examples/26-nine-patch/panel.png")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"t.css": {Data: []byte(".wide { width: 60px; height: 30px; }")}, "panel.png": {Data: panel}}
	d := usual.Document(kit.Theme(), css.Stylesheet(files, "t.css"))
	natural := kit.Image("panel.png")
	wide := kit.Image("panel.png", ui.Class("wide", "kit-keep-aspect-centered"))
	tile := kit.TileImage("panel.png", ui.Class("wide"))
	d.Body().Append(html.Div(natural), html.Div(wide), tile)
	d.Layout(geom.V2(200, 200))
	assert.Empty(t, d.Warnings())
	assert.Equal(t, geom.Vec2{X: 24, Y: 24}, geom.Vec2{X: d.BorderBox(natural).W, Y: d.BorderBox(natural).H},
		"its picture's size")
	assert.Equal(t, geom.Vec2{X: 60, Y: 30}, geom.Vec2{X: d.BorderBox(wide).W, Y: d.BorderBox(wide).H})
	assert.Equal(t, float32(60), d.BorderBox(tile).W)
	assert.Equal(t, []string{"kit-image", "wide", "kit-keep-aspect-centered"}, wide.Classes())
}
