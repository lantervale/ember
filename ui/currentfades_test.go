package ui_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// currentValues are what an element may have as currentcolor: a property, its value, and
// where the style holds the colour.
func currentValues() map[string]struct {
	value string
	shown func(s *computed.Computed) color.Color
} {
	type given = struct {
		value string
		shown func(s *computed.Computed) color.Color
	}

	return map[string]given{
		"background-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.Background },
		},
		"border-top-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.BorderColor.Top },
		},
		"outline-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.OutlineColor },
		},
		"text-decoration-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.TextDecoration.Color },
		},
		"-webkit-text-fill-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.Fill() },
		},
		"caret-color": {
			value: "currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.CaretColor },
		},
		"box-shadow": {
			value: "1px 2px 3px currentcolor",
			shown: func(s *computed.Computed) color.Color { return s.Shadows[0].Color },
		},
		"text-shadow": {
			value: "1px 2px 3px",
			shown: func(s *computed.Computed) color.Color { return s.TextShadows[0].Color },
		},
		"filter": {
			value: "drop-shadow(1px 2px 3px currentcolor)",
			shown: func(s *computed.Computed) color.Color { return s.Filters[0].Shadow.Color },
		},
		"backdrop-filter": {
			value: "drop-shadow(1px 2px 3px)",
			shown: func(s *computed.Computed) color.Color { return s.BackdropFilters[0].Shadow.Color },
		},
	}
}

// currentSheets are the ways an element, #it in #top, comes to have a property as
// currentcolor while a colour fades: %[1]s is the property, %[2]s its value.
func currentSheets() map[string]string {
	return map[string]string{
		"on the element that fades": "#it { %[1]s: %[2]s; } .on #it { animation: fades 1s linear; }",
		"below it":                  "#it { %[1]s: %[2]s; } .on #top { animation: fades 1s linear; }",
		"taken from it": "#top { %[1]s: %[2]s; } #it { %[1]s: inherit; } " +
			".on #top { animation: fades 1s linear; }",
		"in a keyframe": "@keyframes keeps { from, to { %[1]s: %[2]s; } } " +
			".on #top { animation: fades 1s linear; } .on #it { animation: keeps 1s linear; }",
		"in a transition": "#it { %[1]s: %[2]s; } #top { color: rgb(0, 0, 0); transition: color 1s linear; } " +
			".on #top { color: rgb(100, 200, 60); }",
	}
}

const colourFades = `
	@keyframes fades { from { color: rgb(0, 0, 0); } to { color: rgb(100, 200, 60); } }
	#it { border: 2px solid; outline: 2px solid; text-decoration: underline; }
`

// What an element has as currentcolor is drawn and read in the colour it shows, at each frame
// of a colour that fades on it or above it.
func TestCurrentColourFollowsAColourThatFades(t *testing.T) {
	t.Parallel()
	for way, sheet := range currentSheets() {
		for property, given := range currentValues() {
			t.Run(property+" "+way, func(t *testing.T) {
				t.Parallel()
				it := html.P(ui.ID("it"), ui.Text("text"))
				top := html.Div(ui.ID("top"), it)
				page := html.Div(top)
				rules := colourFades + fmt.Sprintf(sheet, property, given.value)
				l := liveDocWith(t, []ui.DocumentOption{css.CSS(rules)}, page)
				page.AddClass("on")
				l.frames(3)

				seen := map[color.Color]bool{}
				for range 20 {
					l.frames(1)
					shown := dom.Data(it).Shown
					seen[shown.Color] = true
					assert.True(t, alike(shown.Color, given.shown(shown)), "drawn")

					colour, _ := css.ComputedValue(l.doc, it, "color")
					read, _ := css.ComputedValue(l.doc, it, property)
					assert.True(t, strings.Contains(read, colour), "%s read in %s", read, colour)
				}
				assert.Greater(t, len(seen), 15, "the colour fades")
			})
		}
	}
}

// alike reports whether a and b are one colour, but for what blending it with itself rounds.
func alike(a, b color.Color) bool {
	const hair = 1e-6
	apart := max(
		math.Abs(float64(a.R-b.R)),
		math.Abs(float64(a.G-b.G)),
		math.Abs(float64(a.B-b.B)),
		math.Abs(float64(a.A-b.A)),
	)

	return apart < hair
}

// Nothing is styled again for it at a frame, and nothing is left once the fade is over.
func TestAFadingColourRestylesNothing(t *testing.T) {
	it := html.P(ui.ID("it"), css.Style("background-color: currentcolor"), ui.Text("text"))
	page := html.Div(html.Div(ui.ID("top"), it))
	l := liveDocWith(t, []ui.DocumentOption{
		css.CSS(colourFades + ".on #top { animation: fades 0.5s linear; }"),
	}, page)
	page.AddClass("on")
	l.frames(2)
	restyled := ui.Restyled(l.doc)

	l.frames(20)
	assert.Equal(t, restyled, ui.Restyled(l.doc))

	l.frames(30)
	assert.Same(t, dom.Data(it).Style, dom.Data(it).Shown)
}

// An element that showed the colour of one above it hands down its own once that fades.
func TestAColourThatFadesUnderOneThatDidIsHandedDown(t *testing.T) {
	below := html.P(ui.Text("text"))
	middle := html.Div(below)
	top := html.Div(ui.Class("fading"), middle)
	l := liveDocWith(t, []ui.DocumentOption{
		css.CSS(colourFades + ".fading { animation: fades 1s linear; }"),
	}, top)
	l.frames(5)

	top.RemoveClass("fading")
	middle.AddClass("fading")
	l.frames(20)

	assert.NotEqual(t, dom.Data(middle).Style.Color, dom.Data(middle).Shown.Color, "it fades")
	assert.Equal(t, dom.Data(middle).Shown.Color, dom.Data(below).Shown.Color)
}

// A colour taken from a parent that has it as currentcolor is the element's own, drawn and read.
func TestAnInheritedCurrentColourIsTheElementsOwn(t *testing.T) {
	t.Parallel()
	for _, property := range []string{"background-color", "border-top-color", "outline-color", "caret-color"} {
		child := html.P(css.Style(property + ": inherit; color: rgb(1, 2, 3)"))
		parent := html.Div(css.Style(property+": currentcolor; color: rgb(200, 0, 0)"), child)
		l := liveDocWith(t, nil, parent)

		own, _ := css.ComputedValue(l.doc, child, property)
		assert.Equal(t, "#010203", own, property)
		above, _ := css.ComputedValue(l.doc, parent, property)
		assert.Equal(t, "#c80000", above, property)
	}
}
