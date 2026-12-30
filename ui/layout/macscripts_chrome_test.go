//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// Each script is as wide as in Chrome, at each of its words: in the same face, and shaped the same. Three
// are left out: Malayalam and a word of Sinhala need the kinds of morx that are not read (ember#1876), and
// a line of Tamil is a pixel taller.
func TestAScriptThatNamesNoFontIsAsWideOnAMacAsInChrome(t *testing.T) {
	needs(t, "Lao Sangam MN", "Kohinoor Bangla", "Noto Sans Kannada")
	families := ui.GenericFamilies(ui.Families{
		Serif:     []string{"Times"},
		SansSerif: []string{"Helvetica"},
		Monospace: []string{"Courier"},
		Initial:   []string{"Times"},
	})
	for name, words := range map[string][]string{
		"Lao":      {"ພາສາລາວ", "ກໍ່", "ນ້ຳ", "ທີ່", "ຂຽນ"},
		"Khmer":    {"ភាសាខ្មែរ", "ស្ត្រី", "ព្រះ"},
		"Myanmar":  {"မြန်မာဘာသာ", "ကျေးဇူး"},
		"Bengali":  {"বাংলা", "ভাষা", "ক্ষুদ্র"},
		"Telugu":   {"తెలుగు", "భాష", "క్షేమం"},
		"Kannada":  {"ಕನ್ನಡ", "ಭಾಷೆ"},
		"Gujarati": {"ગુજરાતી", "ભાષા", "ક્ષેમ"},
		"Gurmukhi": {"ਪੰਜਾਬੀ", "ਭਾਸ਼ਾ", "ਪ੍ਰੇਮ"},
		"Oriya":    {"ଓଡ଼ିଆ", "ଭାଷା", "କ୍ଷେତ୍ର"},
		"Sinhala":  {"සිංහල", "භාෂාව"},
		"Tibetan":  {"བོད་སྐད་ཡིག", "སྒྲ", "བསྒྲུབས"},
		"Armenian": {"Հայերեն", "լեզու"},
		"Georgian": {"ქართული", "ენა"},
		"Yi":       {"ꆈꌠꉙ", "ꁱꂷ"},
	} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(ui.SystemFonts(), families, css.CSS(`
				body {
					font-family: sans-serif;
					font-size: 24px;
				}

				span {
					display: inline-block;
				}
			`))
			for _, word := range words {
				d.Body().Append(html.Div(html.Span(ui.Text(word))))
			}
			size := geom.V2(400, 300)
			d.Layout(size)
			fonts.Of(d).Await()

			r := uichrome.Match(t, d, size)
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
