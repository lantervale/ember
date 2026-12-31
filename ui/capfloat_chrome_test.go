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

// TestAFloatBesideADropCapAsInChrome puts a float in the second and third lines beside a drop
// cap and after them, to the cap's side and to the other. The size leaves 3 px after the last
// word of each line, for the wider letter of Chrome on Linux and Windows (capRoom).
func TestAFloatBesideADropCapAsInChrome(t *testing.T) {
	for _, line := range []string{
		"direction: ltr",
		"direction: rtl",
		"writing-mode: vertical-rl",
		"writing-mode: vertical-lr",
	} {
		for _, side := range []string{"left", "right"} {
			for _, size := range []string{"24px", "90px"} {
				t.Run(fmt.Sprintf("%s, %s, %s", line, side, size), func(t *testing.T) {
					d := usual.Document(css.CSS(`
						body { margin: 0; padding: 20px; }
						p { margin: 0 0 20px; width: 194px; height: 194px; font: 16px/20px Go; ` + line + ` }
						p::first-letter { initial-letter: 3; }
						b { width: ` + size + `; height: ` + size + `; float: ` + side + `; }
					`))
					for _, before := range []int{8, 12, 17} {
						words := []ui.Arg{ui.Text("Xe ")}
						for i := range 20 {
							if i == before {
								words = append(words, html.B())
							}
							words = append(words, html.Span(ui.Text("ab")), ui.Text(" "))
						}
						d.Body().Append(html.P(words...))
					}
					uichrome.MatchWithin(t, d, geom.V2(300, 700), capRoom())
				})
			}
		}
	}
}

// TestAFloatBesideADropCapAmongOthersAsInChrome has other floats on the cap's side: a short or
// a tall one before the paragraph, and a tall one before a block in it, with more text and a
// float after that. The width leaves 3 px after each line too.
func TestAFloatBesideADropCapAmongOthersAsInChrome(t *testing.T) {
	words := func(n int) []ui.Arg {
		var said []ui.Arg
		for range n {
			said = append(said, html.Span(ui.Text("ab")), ui.Text(" "))
		}

		return said
	}
	for _, tall := range []string{"30px", "150px"} {
		for _, side := range []string{"left", "right"} {
			t.Run(tall+" "+side, func(t *testing.T) {
				d := usual.Document(css.CSS(`
					body { margin: 0; padding: 20px; width: 266px; }
					section { height: 300px; }
					p, div { margin: 0; font: 16px/20px Go; }
					p::first-letter, div::first-letter { initial-letter: 3; }
					i { width: 40px; height: ` + tall + `; float: ` + side + `; }
					b { width: 24px; height: 24px; float: ` + side + `; }
				`))

				before := append([]ui.Arg{ui.Text("Xe ")}, words(11)...)
				before = append(before, html.B())
				before = append(before, words(20)...)
				d.Body().Append(html.Section(html.I(), html.P(before...)))

				inside := append([]ui.Arg{ui.Text("Xe ")}, words(18)...)
				inside = append(inside, html.I())
				inside = append(inside, words(12)...)
				inside = append(inside, html.Section(css.Style("height: 10px")))
				inside = append(inside, words(14)...)
				inside = append(inside, html.B())
				inside = append(inside, words(20)...)
				d.Body().Append(html.Div(inside...))

				uichrome.MatchWithin(t, d, geom.V2(300, 700), capRoom())
			})
		}
	}
}
