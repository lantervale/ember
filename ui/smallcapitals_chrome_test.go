//go:build chrome

package ui_test

import (
	"encoding/json"
	"runtime"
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

// TestSmallCapitalsStandBesideSpacesAsInChrome has a long line of Times, which kerns its capitals with
// spaces: a word is off by all that the words before it are.
func TestSmallCapitalsStandBesideSpacesAsInChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the widths are those of macOS's Times")
	}

	const words = "AWAY Vat to The A WAY Yes TAVERN a Try "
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
			var line []ui.Arg
			var marks []*ui.Node
			for range 6 {
				mark := html.I(ui.Attr("style", "display: inline-block; width: 1px; height: 1px"))
				line = append(line, ui.Text(words), mark)
				marks = append(marks, mark)
			}
			d.Body().Append(html.P(line...))

			size := geom.V2(3000, 100)

			// asked before ember has read Times, or the page would carry it as a web font, which
			// Chrome strips of its kern table
			found, err := uichrome.Eval(d, size,
				`return [...document.querySelectorAll("i")].map(i => i.getBoundingClientRect().x)`)
			require.NoError(t, err)
			var want []float32
			require.NoError(t, json.Unmarshal(found, &want))

			d.Layout(size)
			fonts.Of(d).Await()
			d.Layout(size)

			require.Len(t, want, len(marks))
			for i, mark := range marks {
				assert.InDelta(t, want[i], d.BorderBox(mark).X, 0.5, "after %d times the words", i+1)
			}
		})
	}
}
