//go:build chrome

package ui_test

import (
	"fmt"
	"math"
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

// TestARegisteredCustomPropertyAddsAsInChrome lays keyframes on the element's own value, for
// each type a property is registered with.
func TestARegisteredCustomPropertyAddsAsInChrome(t *testing.T) {
	// the first of each is its initial value
	kinds := map[string][]string{
		"<length>":              {"0px", "20px", "2em", "-5px"},
		"<percentage>":          {"0%", "20%", "-5%"},
		"<length-percentage>":   {"0px", "20px", "10%", "calc(10% + 5px)", "calc(10% - 50px)"},
		"<number>":              {"0", "2.5", "-4"},
		"<integer>":             {"0", "3", "-4"},
		"<angle>":               {"0deg", "30deg", "0.25turn"},
		"<time>":                {"0s", "2s", "500ms"},
		"<resolution>":          {"1dppx", "2dppx", "96dpi"},
		"<length>#":             {"1px", "10px", "10px, 20px", "1px, 2px, 3px"},
		"<length>+":             {"1px", "10px 20px", "1px 2px 3px"},
		"<color>#":              {"rgb(0, 0, 0)", "rgb(1, 2, 3), rgb(4, 5, 6)", "rgb(7, 8, 9), rgb(1, 1, 1)"},
		"<length> | <number>":   {"1px", "5px", "3"},
		"auto | <length>":       {"auto", "5px"},
		"<custom-ident>":        {"a", "b"},
		"<string>":              {`"x"`, `"y"`},
		"*":                     {"1px", "2px"},
		"<transform-function>":  {"scale(1)", "translateX(10px)", "translateX(20%)", "rotate(30deg)", "scale(2)", "scale(3)"},
		"<transform-function>#": {"scale(1)", "rotate(10deg), scale(2)", "rotate(20deg), scale(3)"},
		"<color>": {
			"rgb(0, 0, 0)",
			"rgb(10, 200, 30)",
			"rgb(90 60 0 / 0.5)",
			"rgb(9 80 70 / 0.2)",
			"currentcolor",
		},
		"<color> | none":        {"none", "rgb(0 100 0 / 0.5)", "rgb(90 60 0 / 0.5)", "rgb(9 80 70)"},
		"<transform-function>+": {"scale(1)", "scale(3)", "scale(2) scale(5)", "rotate(10deg)", "scale(2) translateX(5px)"},
		"<transform-list>": {
			"scale(1)",
			"translateX(10px) rotate(10deg)",
			"translateX(5px) rotate(20deg)",
			"rotate(40deg)",
			"scale(2)",
			"scale(3) scale(5)",
		},
	}
	page := (&addingPage{}).at(0.3)
	for syntax, values := range kinds {
		property := page.registers(syntax, values[0], false)
		for _, own := range append([]string{""}, values[1:]...) {
			for _, from := range values {
				for _, to := range values {
					for _, composition := range []string{"add", "accumulate"} {
						page.lays(property, own, composition, [2]string{from, to})
					}
				}
			}
		}
	}

	page.matchesChrome(t)
}

// TestARegisteredCustomPropertyAddsOverAnAnimation lays an animation over another of the same
// property, one that inherits or not: with a keyframe left out, an end that replaces, and a
// value that is a keyword, that is refused or that reads itself.
func TestARegisteredCustomPropertyAddsOverAnAnimation(t *testing.T) {
	page := (&addingPage{}).at(0.3)
	for _, inherits := range []bool{false, true} {
		property := page.registers("<length>", "1px", inherits)
		itself := "calc(var(" + property + ") + 1px)"
		laid := [][2]string{
			{"1000px", "2000px"},
			{"", "1000px"},
			{"1000px", ""},
			{"1000px; animation-composition: add", "2000px; animation-composition: replace"},
			{"1em", "2em"},
			{"initial", "initial"},
			{"inherit", "inherit"},
			{"unset", "revert"},
			{"var(--missing)", "var(--missing)"},
			{"red", "red"},
			{"red", "100px"},
			{"100px", "red"},
			{"", "red"},
			{"red", ""},
			{"100px", itself},
			{itself, "100px"},
			{"", itself},
			{itself, ""},
			{itself, "red"},
			{"initial", "100px"},
			{"var(--missing)", "100px"},
			{itself, itself},
			{"red", "calc(1px + 2px)"},
		}
		for _, own := range []string{"", "20px", "2em", "20px !important"} {
			for _, composition := range []string{"replace", "add", "accumulate", "replace, add", "add, replace"} {
				for _, over := range laid {
					page.at(0.3).lays(property, own, composition, over)
					page.at(0.3).lays(property, own, composition, [2]string{"100px", "200px"}, over)
					page.at(0.7).lays(property, own, composition, over)
					page.at(0.3).lays(property, own, composition, over, [2]string{"100px", "200px"})
					page.at(0.3).lays(property, own, composition, over, [2]string{"", "200px"})
				}
			}
		}
	}

	for _, property := range []string{page.registers("<string>", `"x"`, false), page.names()} {
		for _, own := range []string{"", `"own"`} {
			for _, composition := range []string{"replace", "add", "accumulate", "replace, add", "add, replace"} {
				for _, over := range [][2]string{{`"a"`, `"b"`}, {"", `"b"`}, {`"a"`, ""}} {
					for _, along := range []float64{0.3, 0.7} {
						page.at(along).lays(property, own, composition, over)
						page.at(along).lays(property, own, composition, [2]string{`"c"`, `"d"`}, over)
						page.at(along).lays(property, own, composition, [2]string{"", `"d"`}, over)
					}
				}
			}
		}
	}

	page.matchesChrome(t)
}

// TestColoursOfOneOpacityAddAsInChrome lays colours of a page on others, of the same opacity or
// not: Chrome mixes the two keyframes, then keeps an opacity that is under them too.
func TestColoursOfOneOpacityAddAsInChrome(t *testing.T) {
	half, other, third := "rgb(100 100 0 / 0.5)", "rgb(30 40 250 / 0.5)", "rgb(80 10 20 / 0.5)"
	quarter, opaque := "rgb(40 60 80 / 0.25)", "rgb(10 20 30)"
	pairs := [][2]string{
		{other, third},
		{"", other},
		{other, ""},
		{quarter, quarter},
		{other, quarter},
		{opaque, opaque},
	}
	page := (&addingPage{}).at(0.3)
	for _, property := range []string{"background-color", "color", "border-top-color", "caret-color"} {
		page.properties = append(page.properties, property)
		for _, own := range []string{half, quarter, opaque, "transparent"} {
			for _, composition := range []string{"add", "accumulate", "replace, add", "add, replace"} {
				for _, under := range pairs {
					page.lays(property, own, composition, under)
					for _, over := range pairs {
						page.lays(property, own, composition, under, over)
					}
				}
			}
		}
	}

	for _, own := range []string{half, quarter, opaque} {
		for _, composition := range []string{"add", "accumulate"} {
			page.at(0.7).lays("caret-color", own, composition, [2]string{"auto", half})
			page.at(0.3).lays("caret-color", own, composition, [2]string{half, "auto"})
			page.at(0.3).lays("caret-color", own, composition, [2]string{opaque, "auto"})
		}
	}

	page.matchesChrome(t)
}

// addingPage is a page of elements whose properties are animated.
type addingPage struct {
	sheet      strings.Builder
	properties []string
	cases      []addingCase
	// along is how far the animations laid now are along.
	along float64
}

type addingCase struct{ property, name string }

// at has the animations laid next stand at along of their way.
func (a *addingPage) at(along float64) *addingPage {
	a.along = along

	return a
}

// names gives the page a property of its own, that is not registered.
func (a *addingPage) names() string {
	property := fmt.Sprintf("--p%d", len(a.properties))
	a.properties = append(a.properties, property)

	return property
}

// registers is names, for a property that is registered.
func (a *addingPage) registers(syntax, initial string, inherits bool) string {
	property := a.names()
	fmt.Fprintf(
		&a.sheet,
		"@property %s { syntax: %q; inherits: %v; initial-value: %s; }\n",
		property,
		syntax,
		inherits,
		initial,
	)

	return property
}

// lays adds an element that has property as own, unless empty, and an animation of each of
// frames, its two ends; an empty end is left out.
func (a *addingPage) lays(property, own, composition string, frames ...[2]string) {
	at := len(a.cases)
	running := make([]string, 0, len(frames))
	for i, ends := range frames {
		name := fmt.Sprintf("a%d-%d", at, i)
		running = append(running, fmt.Sprintf("%s 10s -%gs linear paused", name, a.along*10))
		fmt.Fprintf(&a.sheet, "@keyframes %s {", name)
		for end, value := range ends {
			if value != "" {
				fmt.Fprintf(&a.sheet, " %d%% { %s: %s }", end*100, property, value)
			}
		}
		a.sheet.WriteString(" }\n")
	}
	declared := ""
	if own != "" {
		declared = property + ": " + own + ";"
	}
	fmt.Fprintf(
		&a.sheet,
		".t%d { %s animation: %s; animation-composition: %s; }\n",
		at,
		declared,
		strings.Join(running, ", "),
		composition,
	)
	a.cases = append(a.cases, addingCase{
		property: property,
		name:     fmt.Sprintf("%s, %q under %q at %g", composition, own, frames, a.along),
	})
}

// matchesChrome compares the property of each element. Functions of transforms that do not match
// are left out, which Chrome mixes as matrices.
func (a *addingPage) matchesChrome(t *testing.T) {
	t.Helper()
	d := usual.Document()
	css.AddSheet(d, "body { margin: 0; font: 10px monospace; color: rgb(1, 2, 3); }\n"+a.sheet.String())
	for i := range a.cases {
		d.Body().Append(html.Div(ui.Class(fmt.Sprint("t", i))))
	}
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	ember.New().AddEntities(win).RunFrames(2)
	styles, err := uichrome.Styles(d, geom.V2(800, 600), a.properties)
	require.NoError(t, err)

	spelled := strings.NewReplacer("rotateZ(", "rotate(", "scaleX(1)", "scale(1)")
	compared := 0
	for i, n := range d.Body().Children() {
		c := a.cases[i]
		want := spelled.Replace(styles[i+2][c.property])
		if strings.Contains(want, "matrix3d(") {
			continue
		}
		got, _ := css.ComputedValue(d, n, c.property)
		assert.True(t, sameText(want, got), "%s: Chrome has %s, ember %s", c.name, want, got)
		compared++
	}
	assert.Greater(t, compared, len(a.cases)/2)
}

// sameText reports whether two values are one but for a channel of a colour rounded the other
// way, and an opacity as near.
func sameText(a, b string) bool {
	if a == b {
		return true
	}
	as, isColour := channelsOf(a)
	bs, isToo := channelsOf(b)
	if !isColour || !isToo || len(as) != len(bs) {
		return false
	}
	for i := range as {
		near := 1.01
		if i%4 == 3 {
			near = 1.01 / 255
		}
		if math.Abs(as[i]-bs[i]) > near {
			return false
		}
	}

	return true
}

// channelsOf are the red, green, blue and opacity of each colour of a list, written as rgb(),
// rgba() or in hexadecimal digits.
func channelsOf(value string) ([]float64, bool) {
	var out []float64
	for one := range strings.SplitSeq(strings.ReplaceAll(value, ")", ")|"), "|") {
		one = strings.TrimLeft(one, ", ")
		if one == "" {
			continue
		}
		digits, isHex := strings.CutPrefix(one, "#")
		if isHex {
			out = append(out, hexChannels(digits)...)
			continue
		}
		_, inside, isRGB := strings.Cut(one, "(")
		if !isRGB || !strings.HasPrefix(one, "rgb") {
			return nil, false
		}
		parts := strings.Split(strings.TrimSuffix(inside, ")"), ", ")
		if len(parts) == 3 {
			parts = append(parts, "1")
		}
		for _, part := range parts {
			channel, _ := strconv.ParseFloat(part, 64)
			out = append(out, channel)
		}
	}

	return out, true
}

func hexChannels(digits string) []float64 {
	if len(digits) == 6 {
		digits += "ff"
	}
	whole, _ := strconv.ParseUint(digits, 16, 32)

	return []float64{
		float64(whole >> 24),
		float64(whole >> 16 & 0xff),
		float64(whole >> 8 & 0xff),
		float64(whole&0xff) / 255,
	}
}
