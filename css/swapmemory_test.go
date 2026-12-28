package css_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// themeOf is a theme's sheet, no word of which is another theme's.
func themeOf(turn int) string {
	const rules = 1000
	var b strings.Builder
	fmt.Fprintf(&b, ".text { color: #%06x; --theme-%d: value%[2]d; font-family: Face%[2]d }\n", turn, turn)
	for rule := range rules {
		fmt.Fprintf(&b, ".part%d-%d > .text::before { content: \"theme %[1]d\"; --name%[1]d-%[2]d: %[2]d }\n", turn, rule)
	}

	return b.String()
}

func heldNow() uint64 {
	var stats runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

// The names of a sheet are parts of its text: were one of them kept by the page when the
// sheet goes, the whole text would stay.
func TestAPageThatSwapsItsSheetsKeepsNoneOfTheOldOnes(t *testing.T) {
	const (
		swaps = 100
		few   = 10
	)
	// the sheets kept for the next page that asks for them are another matter, with a limit
	css.KeepParsedSheets(0)
	defer css.KeepParsedSheets(ui.DefaultKeptSheets)

	for name, swap := range map[string]func(doc *ui.Document, old *ui.Sheet, text string) *ui.Sheet{
		"one taken away for another": func(doc *ui.Document, old *ui.Sheet, text string) *ui.Sheet {
			old.Remove()

			return css.AddSheet(doc, text)
		},
		"one written again": func(_ *ui.Document, old *ui.Sheet, text string) *ui.Sheet {
			css.Replace(old, text)

			return old
		},
	} {
		text := html.P(ui.Class("text"), ui.Text("a text"))
		doc := usual.Document(ui.BrowserSheets())
		doc.Body().Append(text)
		show := func() {
			doc.Layout(geom.V2(400, 300))
			css.ComputedValue(doc, text, "font-family")
		}
		sheet := css.AddSheet(doc, themeOf(0))
		show()
		one := heldNow()

		for turn := range swaps {
			sheet = swap(doc, sheet, themeOf(1+turn))
			show()
		}
		after := heldNow()

		t.Logf("%s: %d KB after the first, %d KB after %d more of %d KB",
			name, one>>10, after>>10, swaps, len(themeOf(swaps))>>10)
		assert.Less(t, after, one+uint64(few*len(themeOf(swaps))), name)
		runtime.KeepAlive(doc)
	}
}
