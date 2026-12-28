//go:build chrome

package ui_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestAKeyframesUnitsAreOfTheFontItsElementShows has keyframes move an element's font and
// lengths in units of it: each is of the font as it stands, not of its keyframe's.
func TestAKeyframesUnitsAreOfTheFontItsElementShows(t *testing.T) {
	fonts := map[string][2]string{
		"both":         {"font-size: 10px;", "font-size: 20px;"},
		"from alone":   {"font-size: 10px;", ""},
		"to alone":     {"", "font-size: 20px;"},
		"in em":        {"font-size: 2em;", "font-size: 4em;"},
		"line height":  {"font-size: 10px; line-height: 20px;", "font-size: 20px; line-height: 40px;"},
		"line in em":   {"font-size: 10px; line-height: 2em;", "font-size: 20px; line-height: 3em;"},
		"line alone":   {"line-height: 20px;", "line-height: 40px;"},
		"shorthand":    {"font: 10px/2em monospace;", "font: 20px/30px monospace;"},
		"none":         {"", ""},
		"flipped font": {"font-weight: 400; font-size: 1em;", "font-weight: 700; font-size: 3em;"},
	}
	lengths := map[string][2]string{
		"em":           {"10em", "20em"},
		"px":           {"100px", "200px"},
		"em and px":    {"10em", "30px"},
		"calc":         {"calc(1em + 5px)", "calc(2em + 5px)"},
		"lh":           {"1lh", "2lh"},
		"ch":           {"1ch", "2ch"},
		"a variable":   {"var(--v)", "20em"},
		"the elements": {"", "20em"},
	}
	plain := []string{"width", "padding-left", "letter-spacing", "margin-top", "translate", "--length", "--inherited"}
	var sheet strings.Builder
	sheet.WriteString(`
		@property --length { syntax: "<length>"; inherits: false; initial-value: 0px; }
		@property --inherited { syntax: "<length>"; inherits: true; initial-value: 0px; }
		body { margin: 0; font: 8px/12px monospace; }
		.test { --v: 10em; font-size: 4px; width: 3em; padding-left: 1em; translate: 2em; --length: 5em; }
	`)
	names := []string{}
	d := usual.Document()
	add := func(name, font, length string, apart bool) {
		n := len(names)
		f, l := fonts[font], lengths[length]
		frame := func(i int) string {
			if l[i] == "" {
				return ""
			}
			var out strings.Builder
			for _, p := range plain {
				fmt.Fprintf(&out, "%s: %s; ", p, l[i])
			}

			return out.String()
		}
		moves := fmt.Sprintf("f%d 10s -4s linear paused, l%d 10s -4s linear paused", n, n)
		if apart {
			moves = fmt.Sprintf("l%d 10s -4s linear paused, f%d 10s -4s linear paused", n, n)
		}
		fmt.Fprintf(&sheet, "@keyframes f%d { from { %s } to { %s } }\n", n, f[0], f[1])
		fmt.Fprintf(&sheet, "@keyframes l%d { from { %s } to { %s } }\n", n, frame(0), frame(1))
		fmt.Fprintf(&sheet, "@keyframes b%d { from { %s %s } to { %s %s } }\n", n, f[0], frame(0), f[1], frame(1))
		if name == "one" {
			moves = fmt.Sprintf("b%d 10s -4s linear paused", n)
		}
		fmt.Fprintf(&sheet, ".t%d { animation: %s; }\n", n, moves)
		names = append(names, strings.Join([]string{name, font, length}, " | "))
		d.Body().Append(html.Div(ui.Class("test", fmt.Sprint("t", n))))
	}
	for font := range fonts {
		for length := range lengths {
			add("one", font, length, false)
			add("two", font, length, false)
			add("two, the lengths first", font, length, true)
		}
	}
	css.AddSheet(d, sheet.String())
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	ember.New().AddEntities(win).RunFrames(2)

	props := append([]string{"font-size", "line-height"}, plain...)
	styles, err := uichrome.Styles(d, geom.V2(800, 600), props)
	require.NoError(t, err)
	require.Len(t, styles, len(names)+2, "html, body and the elements")

	// Chrome has a character of the font 0.3% wider
	const near = 0.1
	for i, n := range d.Body().Children() {
		for _, p := range props {
			want := points(t, styles[i+2][p])
			got, _ := css.ComputedValue(d, n, p)
			assert.InDelta(t, want, points(t, got), near, "%s: %s", names[i], p)
		}
	}
}

// points is a computed length, 0 for a keyword.
func points(t *testing.T, value string) float64 {
	t.Helper()
	number, isLength := strings.CutSuffix(value, "px")
	if !isLength {
		return 0
	}
	v, err := strconv.ParseFloat(number, 64)
	require.NoError(t, err)

	return v
}
