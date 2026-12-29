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
// lengths in units of it: each is of the font as it stands, not of its keyframe's. A keyframe that
// adds does so to the element's own length, which is of its font without the animation.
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
	add := func(name, font, length, composition string, apart bool) {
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
		fmt.Fprintf(&sheet, ".t%d { animation: %s; animation-composition: %s; }\n", n, moves, composition)
		names = append(names, strings.Join([]string{name, font, length, composition}, " | "))
		d.Body().Append(html.Div(ui.Class("test", fmt.Sprint("t", n))))
	}
	for font := range fonts {
		for length := range lengths {
			for _, composition := range []string{"replace", "add", "accumulate"} {
				add("one", font, length, composition, false)
				add("two", font, length, composition, false)
				add("two, the lengths first", font, length, composition, true)
			}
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
			adds := !strings.HasSuffix(names[i], "replace")
			if adds && p == "--length" {
				continue // a registered custom property does not add yet (#2108)
			}
			want := points(t, styles[i+2][p])
			got, _ := css.ComputedValue(d, n, p)
			assert.InDelta(t, want, points(t, got), near, "%s: %s", names[i], p)
		}
	}
}

// TestALineHeightAndATabAdd lays keyframes of each kind on an element's own value. A line of 0 is
// left out: ember keeps it as 0px, which adds to no number.
func TestALineHeightAndATabAdd(t *testing.T) {
	values := map[string][]string{
		"line-height": {"normal", "2", "1.5", "30px", "0px", "2em"},
		"tab-size":    {"4", "2.5", "0", "30px", "0px"},
	}
	var sheet strings.Builder
	sheet.WriteString("body { margin: 0; font: 10px monospace; }\n")
	names := []string{}
	d := usual.Document()
	for property, all := range values {
		for _, own := range all {
			for _, given := range all {
				for _, composition := range []string{"add", "accumulate"} {
					n := len(names)
					fmt.Fprintf(&sheet, "@keyframes a%d { from, to { %s: %s } }\n", n, property, given)
					fmt.Fprintf(&sheet, ".t%d { %s: %s; animation: a%d 1s paused; animation-composition: %s }\n",
						n, property, own, n, composition)
					names = append(names, strings.Join([]string{property, own, given, composition}, " | "))
					d.Body().Append(html.Div(ui.Class(fmt.Sprint("t", n))))
				}
			}
		}
	}
	css.AddSheet(d, sheet.String())
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	ember.New().AddEntities(win).RunFrames(2)

	styles, err := uichrome.Styles(d, geom.V2(800, 600), []string{"line-height", "tab-size"})
	require.NoError(t, err)

	for i, n := range d.Body().Children() {
		property, _, _ := strings.Cut(names[i], " | ")
		got, _ := css.ComputedValue(d, n, property)
		times, notNumber := strconv.ParseFloat(got, 64)
		if notNumber == nil && property == "line-height" {
			got = fmt.Sprintf("%gpx", times*10) // Chrome answers in lengths, of a font of 10px
		}
		assert.Equal(t, styles[i+2][property], got, names[i])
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
