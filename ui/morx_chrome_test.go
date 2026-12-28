//go:build chrome && darwin

package ui_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTheMacsOwnFacesBreakTheirLinesAsInChrome wraps a text full of fi and fl, which the
// Mac's older faces join by their morx table alone, at every width: a line ends at the same
// word as in Chrome, with the ligatures on, off, and with a page's features.
func TestTheMacsOwnFacesBreakTheirLinesAsInChrome(t *testing.T) {
	const text = "The first five officers find a fluffy flag, five fifths of the final field, in flat fine files."
	families := ui.GenericFamilies(ui.Families{
		Serif:     []string{"Times"},
		SansSerif: []string{"Helvetica"},
		Monospace: []string{"Courier"},
		Initial:   []string{"Times"},
	})
	d := usual.Document(ui.SystemFonts(), families, css.CSS(`
		@font-face { font-family: Own; src: local("Times Roman"), local("Times"); }
		body { margin: 0; }
		p { margin: 0; font-size: 40px; line-height: 44px; }
	`))
	fonts := []string{
		"serif", "Times", "Helvetica", "Palatino", "Didot", "Courier", "Menlo", "American Typewriter", "Georgia", "Own",
	}
	settings := []string{
		"", "font-variant-ligatures: none", "letter-spacing: 0.5px", "font-feature-settings: 'liga' 0",
		"text-rendering: optimizeSpeed", "font-weight: bold", "font-style: italic", "font-variant-caps: small-caps",
	}
	var names []string
	var paragraphs []*ui.Node
	for _, font := range fonts {
		for _, setting := range settings {
			for width := 220; width <= 700; width += 40 {
				style := fmt.Sprintf("font-family: %s; width: %dpx; %s", font, width, setting)
				p := html.P(css.Style(style), ui.Text(text))
				d.Body().Append(p)
				names, paragraphs = append(names, style), append(paragraphs, p)
			}
		}
	}
	size := geom.V2(800, 600)
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll("p")].map(p => p.offsetHeight / 44)`)
	require.NoError(t, err)
	var want []float32
	require.NoError(t, json.Unmarshal(found, &want))

	// the local() face comes off the frame
	own := paragraphs[len(paragraphs)-1]
	before := d.BorderBox(own).H
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && d.BorderBox(own).H == before {
		d.Layout(size)
		time.Sleep(10 * time.Millisecond)
	}

	apart := map[string]int{}
	for i, p := range paragraphs {
		if got := d.BorderBox(p).H / 44; got != want[i] {
			apart[names[i]]++
			assert.Equal(t, want[i], got, "lines with %s", names[i])
		}
	}
	t.Logf("%d of %d paragraphs differ", len(apart), len(paragraphs))
}
