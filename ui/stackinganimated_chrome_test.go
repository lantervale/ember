//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnAnimationStacksItsElementAsInChrome has an element without a position over a
// positioned one that comes before it: it is on top where its animation has it stack.
func TestAnAnimationStacksItsElementAsInChrome(t *testing.T) {
	timings := []string{
		"10s linear 5s paused", "10s linear 5s backwards paused", "10s linear -5s paused", "1s linear -2s",
		"1s linear -2s forwards", "",
	}
	values := []struct{ property, none, set string }{
		{"opacity", "1", "0.5"}, {"scale", "none", "1"}, {"rotate", "none", "1deg"}, {"translate", "none", "0px"},
		{"transform", "none", "scale(1)"}, {"filter", "none", "blur(0px)"}, {"backdrop-filter", "none", "blur(0px)"},
		{"clip-path", "none", "inset(0px)"}, {"mask-image", "none", "linear-gradient(black, black)"},
		{"perspective", "none", "100px"},
		{"mix-blend-mode", "normal", "multiply"}, {"isolation", "auto", "isolate"}, {"z-index", "auto", "1"},
		{"color", "red", "blue"},
	}
	var sheet strings.Builder
	sheet.WriteString(`
		body { margin: 0; }
		.page { position: relative; height: 40px; isolation: isolate; font: 20px/30px monospace; }
		.below { position: absolute; top: 0; left: 0; width: 50px; height: 30px; }
		.test { width: 50px; height: 30px; }
	`)
	var names []string
	var pages, tests []*ui.Node
	// a picture is transformed in its line too, unlike any other inline element
	for _, display := range []string{"block", "inline", "inline-block", "picture"} {
		for _, v := range values {
			for _, ends := range [][2]string{{v.none, v.none}, {v.none, v.set}, {v.set, v.none}, {v.set, v.set}} {
				for _, timing := range timings {
					n := len(tests)
					fmt.Fprintf(&sheet, "@keyframes moves%d { from { %s: %s; } to { %s: %s; } }\n",
						n, v.property, ends[0], v.property, ends[1])
					fmt.Fprintf(&sheet, ".moves%d { animation: moves%d %s; }\n", n, n, timing)
					if timing == "" {
						// no animation at all: the last value stands
						fmt.Fprintf(&sheet, ".moves%d { animation: none; %s: %s; }\n", n, v.property, ends[1])
					}
					class := ui.Class("test", fmt.Sprint("moves", n))
					test := html.Div(class, css.Style("display: "+display), ui.Text("mmmm"))
					if display == "picture" {
						test = html.Img(class)
					}
					pages = append(pages, html.Div(ui.Class("page"), html.Div(ui.Class("below")), test))
					tests = append(tests, test)
					names = append(names, strings.Join([]string{display, v.property, ends[0], ends[1], timing}, " | "))
				}
			}
		}
	}
	d := usual.Document(css.CSS(sheet.String()))
	for _, page := range pages {
		d.Body().Append(page)
	}
	size := geom.V2(400, 40*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect();
		return document.elementFromPoint(from.x + 25, from.y + 15) === page.lastElementChild;
	});`)
	require.NoError(t, err)
	var want []bool
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		at := d.BorderBox(page)
		on := d.ElementAt(geom.V2(at.X+25, at.Y+15))
		assert.Equal(t, want[i], on == tests[i], names[i])
	}
}
