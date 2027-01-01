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

// TestTheFloatsOfRules3And7StandAsInChrome has the four pages of CSS2's rules 3 and 7 where
// Chrome, and every other browser, parts from the standard: a float too wide for its block,
// and another in the same formatting context that does not reach into the block
// (css/CSS2/floats, floats-rule3-outside-left-002 and -right-002, floats-rule7-outside-left-001
// and -right-001).
func TestTheFloatsOfRules3And7StandAsInChrome(t *testing.T) {
	pages := []struct{ name, before, block, wide string }{
		{"rule3-outside-left-002", "right", "margin-right: 100px", "float: left; width: 475px"},
		{"rule3-outside-right-002", "left", "margin-left: 100px", "float: right; width: 475px"},
		{"rule7-outside-left-001", "left", "margin-left: 100px", "float: left; width: 425px"},
		{"rule7-outside-right-001", "right", "margin-right: 100px", "float: right; width: 425px"},
	}
	d := usual.Document(css.CSS(`
		section { display: flow-root; width: 600px; }
		main { float: left; width: 500px; height: 500px; }
		i { width: 50px; height: 300px; }
		b { height: 10px; }
	`))
	var floats []*ui.Node
	for _, page := range pages {
		wide := html.B(css.Style(page.wide))
		before := html.I(css.Style("float: " + page.before))
		d.Body().Append(html.Section(html.Main(before, html.Div(css.Style(page.block), wide))))
		floats = append(floats, wide)
	}
	uichrome.Match(t, d, geom.V2(700, 2100))
	for i, wide := range floats {
		context := d.BorderBox(wide.Parent().Parent())
		at := d.BorderBox(wide)
		t.Logf("%s: %v %v, %v wide", pages[i].name, at.X-context.X, at.Y-context.Y, at.W)
	}
}
