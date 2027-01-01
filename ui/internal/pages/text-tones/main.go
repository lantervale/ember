// Text of a web page in greys and in colours, dark on light and light on dark, against Chrome's: on macOS it
// draws light text heavier than dark, in four weights.
package main

import (
	"fmt"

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
	column-gap: 0;
	margin: 0;
	font-family: Arial;
}

div {
	padding: 2px 8px;
	white-space: nowrap;
}

.dark {
	background-color: #121212;
}
`

func main() {
	d := usual.Document(ui.BrowserSheets(), ui.SystemFonts(), css.CSS(sheet))
	for _, ground := range []struct {
		class string
		inks  []string
	}{
		{"light", []string{"#000", "#404040", "#767676", "#36c", "#800080", "#d00"}},
		{"dark", []string{"#fff", "#c0c0c0", "#a0a0a0", "#808080", "#9ecbff", "#fc0"}},
	} {
		for _, ink := range ground.inks {
			for _, size := range []int{12, 14, 16} {
				d.Body().Append(html.Div(
					ui.Class(ground.class),
					css.Style(fmt.Sprintf("color: %s; font-size: %dpx", ink, size)),
					ui.Text("The lamp is lit at dusk "),
					html.B(ui.Text("by the keeper")),
				))
			}
		}
	}
	fonts.Of(d).Await()
	pages.Run(d, 560, 420)
}
