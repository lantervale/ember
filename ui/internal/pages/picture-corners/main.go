// Pictures with round corners, of pixels and of shapes: whole, cut by an
// object-view-box, placed by object-fit, and inside a border and a padding.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
	_ "github.com/lantervale/ember/ui/svg"
)

const sheet = `
html {
	background-color: #ffffff;
}

body {
	margin: 0;
	padding: 10px;
}

img {
	width: 70px;
	height: 70px;
	border-radius: 50%;
}

.cut {
	object-view-box: inset(10% 38% 46% 18%);
}

.contained {
	object-fit: contain;
	object-view-box: inset(40% 10% 20% 10%);
}

.cover {
	object-fit: cover;
	width: 90px;
	border-radius: 20px;
}

.framed {
	box-sizing: border-box;
	border: 6px solid teal;
	padding: 4px;
	border-radius: 24px;
}

.card {
	display: inline-block;
	width: 80px;
	height: 70px;
	overflow: hidden;
	border-radius: 30px;
	background-color: silver;
}

.card > img {
	border-radius: 0 0 30px 0;
}
`

const shapes = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100">
	<rect width="100" height="100" fill="#3060c0"/>
	<rect x="30" y="20" width="30" height="40" fill="#f0b020"/>
</svg>`

// pixels is a 100-pixel picture of what shapes draws.
func pixels() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := range 100 {
		for x := range 100 {
			c := color.RGBA{0x30, 0x60, 0xc0, 0xff}
			if x >= 30 && x < 60 && y >= 20 && y < 60 {
				c = color.RGBA{0xf0, 0xb0, 0x20, 0xff}
			}
			img.Set(x, y, c)
		}
	}

	var b bytes.Buffer
	_ = png.Encode(&b, img)

	return b.Bytes()
}

func main() {
	files := fstest.MapFS{
		"page.css":   {Data: []byte(sheet)},
		"pixels.png": {Data: pixels()},
		"shapes.svg": {Data: []byte(shapes)},
	}
	d := usual.Document(css.Stylesheet(files, "page.css"))

	looks := []string{"", "cut", "contained", "cover", "cover cut", "framed", "framed cut"}
	for _, file := range []string{"pixels.png", "shapes.svg"} {
		for _, look := range looks {
			picture := html.Img(ui.Attr("src", file), ui.Attr("class", look))
			d.Body().Append(picture)
		}

		held := html.Img(ui.Attr("src", file))
		d.Body().Append(html.Div(ui.Class("card"), held))
	}

	pages.Run(d, 440, 360)
}
