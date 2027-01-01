//go:build chrome

package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAFloatInAWordAsInChrome has a float at the start of a word, in its middle and at its
// end, in rooms from less than the word to enough for all.
func TestAFloatInAWordAsInChrome(t *testing.T) {
	texts := [][2]string{
		{"ab", "ab"},
		{"ab", ""},
		{"ab", " ab"},
		{"ab ", "ab"},
		{"xx ab", "ab"},
		{"xx ab", "abcdefgh"},
		{"ab", "ab cd"},
	}
	for _, side := range []string{"left", "right"} {
		t.Run(side, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				p { margin: 0 0 40px; font: 16px/20px Go; }
				b { float: ` + side + `; height: 12px; }
			`))
			for _, text := range texts {
				for _, room := range []int{30, 40, 45, 50, 60, 70, 80, 100, 130} {
					for _, wide := range []int{10, 25} {
						d.Body().Append(html.P(
							css.Style(fmt.Sprintf("width: %dpx", room)),
							html.Span(ui.Text(text[0])),
							html.B(css.Style(fmt.Sprintf("width: %dpx", wide))),
							html.Span(ui.Text(text[1])),
						))
					}
				}
			}
			uichrome.Match(t, d, geom.V2(600, 400))
		})
	}
}
