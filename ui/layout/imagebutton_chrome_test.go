//go:build chrome

package layout_test

import (
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestImageButtonsMatchChrome lays out inputs of type image as a browser's page has them, with their
// picture and without. Each is a flex item, so that where a line puts a picture counts for nothing.
func TestImageButtonsMatchChrome(t *testing.T) {
	src, missing := ui.Attr("src", "small.png"), ui.Attr("src", "missing.png")
	alt, title, value := ui.Attr("alt", "Go now"), ui.Attr("title", "Go now"), ui.Value("Go")
	width, height := ui.Attr("width", "60"), ui.Attr("height", "40")
	for name, args := range map[string][]ui.Arg{
		"its picture":               {src},
		"a width":                   {src, width},
		"a height":                  {src, height},
		"both":                      {src, width, height},
		"a part of the line":        {src, ui.Attr("width", "50%")},
		"disabled":                  {src, ui.Disabled()},
		"padding of its own":        {src, css.Style("padding: 5px; border: 2px solid red")},
		"a style's width":           {src, css.Style("width: 80px")},
		"fitted":                    {src, css.Style("width: 80px; height: 80px; object-fit: contain")},
		"missing, an alt":           {missing, alt},
		"missing, an empty alt":     {missing, ui.Attr("alt", "")},
		"missing, both sizes":       {missing, alt, width, height},
		"none, an alt":              {alt, title, value},
		"none, a title and a value": {title, value},
		"none, a value":             {value},
		"none, larger letters":      {alt, css.Style("font-size: 30px")},
		"none, a width":             {width},
	} {
		t.Run(name, func(t *testing.T) {
			files := fstest.MapFS{
				"page.css":  {Data: []byte(`body { margin: 0; font: 16px Arial } div { display: flex; align-items: flex-start }`)},
				"small.png": {Data: smallPNG()},
			}
			d := usual.Document(ui.BrowserSheets(), css.Stylesheet(files, "page.css"))
			button := html.Input(append([]ui.Arg{ui.Type("image")}, args...)...)
			d.Body().Append(html.Div(button))

			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
