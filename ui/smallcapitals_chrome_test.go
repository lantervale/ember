//go:build chrome

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestSmallCapitalsStandBesideSpacesAsInChrome has a long line of Times, which kerns its capitals with
// spaces: a word is off by all that the words before it are.
func TestSmallCapitalsStandBesideSpacesAsInChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the widths are those of macOS's Times")
	}

	words := []string{"AWAY ", "Vat ", "to ", "The ", "A ", "WAY ", "Yes ", "TAVERN ", "a ", "Try "}
	for name, caps := range map[string]string{
		"small capitals":     "small-caps",
		"all small capitals": "all-small-caps",
		"none":               "normal",
	} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document(ui.SystemFonts(), css.CSS(`
				body {
					margin: 0;
				}

				p {
					margin: 0;
					font: 16px Times;
					font-variant-caps: `+caps+`;
					white-space: nowrap;
				}
			`))
			line := html.P()
			for range 6 {
				for _, word := range words {
					line.Append(ui.Text(word))
				}
				line.Append(html.I(ui.Attr("style", "display: inline-block; width: 1px; height: 1px")))
			}
			d.Body().Append(line)

			uichrome.Match(t, d, geom.V2(3000, 100))
		})
	}
}
