// Modal dialogs that mix with the page or filter it, each held by an element
// that would keep them to itself, were they not in the top layer: a faint one,
// an isolated one, a filtered one and a masked one. The backdrop of the first
// filters the page too.
package main

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
html {
	background-color: #fff;
}

body {
	margin: 0;
	height: 180px;
	background: linear-gradient(90deg, #f6d 0 20%, #2a8 20% 40%, #fe4 40% 60%, #136 60% 80%, #fff 80%);
}

.holder {
	position: absolute;
	top: 10px;
	width: 80px;
	height: 160px;
	background: #060;
}

.faint {
	left: 10px;
	opacity: 0.5;
}

.isolated {
	left: 110px;
	isolation: isolate;
}

.filtered {
	left: 210px;
	filter: brightness(0.6);
}

.masked {
	left: 310px;
	mask-image: linear-gradient(#000, transparent);
}

dialog {
	position: fixed;
	top: 40px;
	width: 60px;
	height: 90px;
	margin: 0;
	padding: 0;
	border: none;
	outline: none;
	background: #852;
}

dialog::backdrop {
	background: transparent;
}

.faint dialog {
	left: 20px;
	mix-blend-mode: plus-lighter;
}

.faint dialog::backdrop {
	backdrop-filter: hue-rotate(40deg);
}

.isolated dialog {
	left: 120px;
	mix-blend-mode: multiply;
}

.filtered dialog {
	left: 220px;
	background: rgba(255, 255, 255, 0.2);
	backdrop-filter: invert(1);
}

.masked dialog {
	left: 320px;
	mix-blend-mode: difference;
}

dialog div {
	margin: 10px;
	height: 30px;
	background: #4bd;
}
`

func main() {
	d := usual.Document(css.CSS(sheet))
	for _, class := range []string{"faint", "isolated", "filtered", "masked"} {
		dialog := html.Dialog(html.Div())
		d.Body().Append(html.Div(ui.Class("holder", class), dialog))
		d.ShowModal(dialog)
	}
	pages.Run(d, 400, 180)
}
