//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// missingPictures are elements whose picture does not show, by name.
func missingPictures() map[string]func() *ui.Node {
	missing := ui.Attr("src", "none.png")

	return map[string]func() *ui.Node{
		"an img with an alt": func() *ui.Node {
			return html.Img(missing, ui.Attr("alt", "Go now"))
		},
		"an img with an alt and a width": func() *ui.Node {
			return html.Img(missing, ui.Attr("alt", "Go now"), ui.Attr("width", "90"))
		},
		"an img with an alt, a width and a height": func() *ui.Node {
			return html.Img(missing, ui.Attr("alt", "Go now"), ui.Attr("width", "90"), ui.Attr("height", "30"))
		},
		"an img without an alt": func() *ui.Node {
			return html.Img(missing)
		},
		"an img with an empty alt": func() *ui.Node {
			return html.Img(missing, ui.Attr("alt", ""))
		},
		"an img of no src": func() *ui.Node {
			return html.Img()
		},
		"an img of no src with an alt": func() *ui.Node {
			return html.Img(ui.Attr("alt", "Go now"))
		},
		"an image button": func() *ui.Node {
			return html.Input(ui.Attr("type", "image"), missing, ui.Attr("alt", "Go now"))
		},
	}
}

// TestAMissingPictureStretchesAsInChrome has what stands for a missing picture, a box with a text in
// it, in the containers that stretch a box and leave a picture at its own size.
func TestAMissingPictureStretchesAsInChrome(t *testing.T) {
	containers := map[string]string{
		"grid":              "display: grid",
		"grid at its start": "display: grid; justify-items: start; align-items: start",
		"vertical grid":     "display: grid; writing-mode: vertical-rl",
		"flex row":          "display: flex",
		"flex column":       "display: flex; flex-direction: column",
		"block":             "display: block",
	}
	pictures := map[string]string{
		"by itself":          "",
		"as a block":         "display: block",
		"between its insets": "position: absolute; inset: 0",
	}
	for name, picture := range missingPictures() {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body {
					margin: 0;
				}

				.room {
					position: relative;
					width: 200px;
					height: 60px;
				}
			`))
			for _, container := range containers {
				for _, own := range pictures {
					room := html.Div(ui.Class("room"), ui.Attr("style", container))
					e := picture()
					e.SetAttr("style", own)
					room.Append(e)
					d.Body().Append(room)
				}
			}

			uichrome.Match(t, d, geom.V2(300, 1200))
		})
	}
}
