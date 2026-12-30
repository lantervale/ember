//go:build chrome && darwin

package ui_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestTheMacsFacesOfMorxAreAsWideAsInChrome sets lines in the faces of the Mac whose morx swaps a glyph by
// those round it, puts some in or in another order, and a word of them alone: as wide as in Chrome.
func TestTheMacsFacesOfMorxAreAsWideAsInChrome(t *testing.T) {
	const (
		latin  = "The first five officers find a fluffy flag, 1/2 of it."
		arabic = "اللغة العربية هي أكثر اللغات السامية تحدثا"
		hebrew = "שלום עולם, זו שורה בעברית"
		thai   = "เขาบอกว่า ตั๋วไปกลับ ชั้นประหยัด น้ำ ผู้ใหญ่ ป่า ฝั่ง"
	)
	d := usual.Document(ui.SystemFonts(), css.CSS(`
		span {
			font-size: 32px;
			white-space: nowrap;
		}
	`))
	var names []string
	var spans []*ui.Node
	add := func(family, text string) {
		span := html.Span(css.Style(fmt.Sprintf("font-family: %q", family)), ui.Text(text))
		d.Body().Append(html.Div(span))
		names, spans = append(names, family+": "+text), append(spans, span)
	}
	// Baskerville and Hoefler Text are left out: ember has their regular faces wrong otherwise.
	for _, family := range []string{"Geneva", "Zapfino", "Lucida Grande"} {
		add(family, latin)
	}
	for _, family := range []string{
		"Al Nile", "Al Tarikh", "Al Bayan", "Baghdad", "Beirut", "Damascus", "DecoType Naskh", "Diwan Kufi",
		"Diwan Thuluth", "Farah", "Geeza Pro", "KufiStandardGK", "Mishafi", "Muna", "Nadeem", "Sana",
	} {
		add(family, arabic)
		add(family, "العربية")
	}
	for _, family := range []string{"Corsiva Hebrew", "New Peninim MT", "Raanana", "Lucida Grande"} {
		add(family, hebrew)
	}
	for _, family := range []string{"Ayuthaya", "Krungthep", "Sathu", "Silom", "Thonburi"} {
		add(family, thai)
		add(family, "ก่")
	}
	for family, text := range map[string]string{
		"Lao MN":           "ພາສາລາວ ກໍ່ ນ້ຳ ທີ່ ຂຽນ",
		"Khmer Sangam MN":  "ភាសាខ្មែរ ស្ត្រី ព្រះ",
		"Khmer MN":         "ភាសាខ្មែរ ស្ត្រី ព្រះ",
		"Sinhala MN":       "සිංහල භාෂාව ක්\u200dරමය",
		"Gurmukhi MN":      "ਪੰਜਾਬੀ ਭਾਸ਼ਾ ਪ੍ਰੇਮ",
		"Kailasa":          "བོད་སྐད་ཡིག སྒྲ",
		"Kokonor":          "བོད་སྐད་ཡིག སྒྲ",
		"Myanmar MN":       "မြန်မာဘာသာ ကျေးဇူး",
		"Telugu Sangam MN": "తెలుగు భాష క్షేమం",
	} {
		add(family, text)
	}

	size := geom.V2(1200, 800)
	found, err := uichrome.Eval(d, size,
		`return [...document.querySelectorAll("span")].map(s => s.getBoundingClientRect().width)`)
	require.NoError(t, err)
	var want []float32
	require.NoError(t, json.Unmarshal(found, &want))
	d.Layout(size)
	fonts.Of(d).Await()
	d.Layout(size)

	for i, span := range spans {
		assert.InDelta(t, want[i], d.BorderBox(span).W, 0.1, names[i])
	}
}
