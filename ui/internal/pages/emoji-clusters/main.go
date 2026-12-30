// Emoji of one character and of several in the machine's colour font against Chrome's: flags, keycaps, skin
// tones, families, and signs that a selector makes emoji or text. The first column names the font, as pages
// made with Tailwind do, and the second does not.
package main

import (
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
	font-size: 24px;
	line-height: 40px;
}

div {
	white-space: nowrap;
}

.named {
	font-family: Helvetica, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol", "Noto Color Emoji";
}

.unnamed {
	font-family: Helvetica;
}
`

func main() {
	d := usual.Document(ui.SystemFonts(), css.CSS(sheet))
	for _, class := range []string{"named", "unnamed"} {
		for _, text := range []string{
			"🌐 😀 ✨ ⌛",
			"a 🇪🇺 🇳🇴 🇸🇪 🇩🇪 z",
			"🇫🇷🇬🇧 🇪 🇽🇽",
			"1\ufe0f\u20e3 #\ufe0f\u20e3 1 2",
			"👍 👍🏽 👋🏿 ✌🏻",
			"👨\u200d👩\u200d👧 👩🏽\u200d💻 🏳\ufe0f\u200d🌈",
			"🏴\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F 🏴",
			"❤ ❤\ufe0f ☺ ☺\ufe0f 😀\ufe0e",
			"™ © ✓ ☀ ☎ ▶",
		} {
			d.Body().Append(html.Div(ui.Class(class), ui.Text(text)))
		}
	}
	fonts.Of(d).Await()
	pages.Run(d, 520, 380)
}
