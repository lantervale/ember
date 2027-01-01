//go:build chrome

package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAFloatTooWideForItsBlockAsInChrome puts a float before a padded block of the same
// formatting context, which it stands beside, touches or reaches into, and floats of several
// widths in the block, some too wide for it. The block is narrower than that context, or wider.
func TestAFloatTooWideForItsBlockAsInChrome(t *testing.T) {
	outers := []string{"0; display: none", "22px", "30px", "31px", "60px"}
	inners := []string{"20px", "60px", "61px", "80px", "140px", "300px"}
	sides := []string{"left", "right"}
	blocks := map[string]string{
		"padded": "padding-inline: 30px; inline-size: 120px",
		"wider":  "inline-size: 260px",
		"pulled": "margin-inline: -40px -25px",
	}
	test := func(line, block string) {
		t.Run(line+", "+block, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				body { margin: 0; }
				main { width: 400px; ` + line + `; }
				section { overflow: hidden; inline-size: 200px; block-size: 90px; font: 16px/20px Go; }
				p { margin: 0; ` + blocks[block] + `; }
				i { block-size: 30px; }
				b { block-size: 12px; }
			`))
			page := html.Main()
			d.Body().Append(page)
			for _, outer := range outers {
				for _, outerSide := range sides {
					for _, inner := range inners {
						for _, innerSide := range sides {
							before := html.I(css.Style("float: " + outerSide + "; inline-size: " + outer))
							wide := css.Style("float: " + innerSide + "; inline-size: " + inner)
							block := html.P(html.B(wide), html.Span(ui.Text("ab")), ui.Text(" "), html.B(wide), html.Span(ui.Text("ab")))
							page.Append(html.Section(before, block))
						}
					}
				}
			}
			uichrome.Match(t, d, geom.V2(400, 11000))
		})
	}
	for _, line := range []string{"direction: ltr", "direction: rtl", "writing-mode: vertical-rl"} {
		for block := range blocks {
			test(line, block)
		}
	}
}
