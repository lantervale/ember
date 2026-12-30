// The scripts that a page names no font for, in the Mac's own against Chrome's: each in the family that
// Chrome falls back to, its vowels and marks at their letters.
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
	font-family: sans-serif;
	font-size: 22px;
	line-height: 34px;
}

div {
	white-space: nowrap;
}

.serif {
	font-family: serif;
}
`

func main() {
	families := ui.GenericFamilies(ui.Families{
		Serif:     []string{"Times"},
		SansSerif: []string{"Helvetica"},
		Monospace: []string{"Courier"},
		Initial:   []string{"Times"},
	})
	d := usual.Document(ui.SystemFonts(), families, css.CSS(sheet))
	for _, class := range []string{"sans", "serif"} {
		for _, text := range []string{
			"ພາສາລາວ ກໍ່ ນ້ຳ ທີ່ ຂຽນ",
			"ភាសាខ្មែរ ស្ត្រី ព្រះ",
			"မြန်မာဘာသာ ကျေးဇူး",
			"বাংলা ভাষা ক্ষুদ্র",
			"தமிழ் மொழி கொடு",
			"తెలుగు భాష క్షేమం",
			"ಕನ್ನಡ ಭಾಷೆ ಕ್ಷೇಮ",
			"മലയാളം ഭാഷ ക്ഷേമം",
			"ગુજરાતી ભાષા ક્ષેમ",
			"ਪੰਜਾਬੀ ਭਾਸ਼ਾ ਪ੍ਰੇਮ",
			"ଓଡ଼ିଆ ଭାଷା କ୍ଷେତ୍ର",
			"සිංහල භාෂාව ක්\u200dරමය",
			"བོད་སྐད་ཡིག སྒྲ",
			"Հայերեն լեզու",
			"ქართული ენა",
			"ꆈꌠꉙ ꁱꂷ",
		} {
			d.Body().Append(html.Div(ui.Class(class), ui.Text(text)))
		}
	}
	fonts.Of(d).Await()
	pages.Run(d, 560, 570)
}
