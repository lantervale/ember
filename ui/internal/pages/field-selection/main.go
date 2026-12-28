// A focused field's selection against Chrome's: its ::selection's
// background-color behind the characters selected and its color on them,
// and no caret beside them.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html { background-color: #fff; }
body { margin: 0; padding: 12px; font-size: 16px; color: #2b2722; }
input { width: 220px; outline: none; caret-color: #c8473d; }
input::selection { background-color: #1a1a1a; color: #ffd54a; }
`

func main() {
	d := usual.Document(css.Stylesheet(fstest.MapFS{"field.css": {Data: []byte(sheet)}}, "field.css"))
	field := html.Input(ui.Attr("value", "the selected words in yellow"), ui.Attr("autofocus", ""))
	d.Body().Append(field)
	d.SetSelectionRange(field, 4, 18)
	pages.Run(d, 320, 60)
}
