// The machine's emoji in text of 8 to 32 pixels against Chrome's: macOS draws them larger than the text on fewer
// than 24 pixels of the screen, in lines as high, with the letters after them moved on.
package main

import (
	"strconv"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html {
	background-color: #fff;
}

body {
	columns: 2;
	padding: 8px;
	color: #000;
	font-family: Arial;
}

div {
	white-space: nowrap;
}
`

func main() {
	d := usual.Document(ui.SystemFonts(), css.CSS(sheet))
	for _, size := range []int{8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 32} {
		d.Body().Append(html.Div(
			css.Style("font-size: "+strconv.Itoa(size)+"px"),
			ui.Text("a😀👍🏽 b❤\ufe0f 👨\u200d👩\u200d👧c 🇫🇷"),
		))
	}
	fonts.Of(d).Await()
	pages.Run(d, 440, 300)
}
