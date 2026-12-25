//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

// colourFunctions are the colours of TestColourFunctionsComputeAsInChrome:
// every space, math in the channels, relative colours and color-mix().
//
//nolint:gochecknoglobals // a test's table
var colourFunctions = []string{
	"hsl(120 100% 25%)", "hsl(120deg 100% 25% / 0.5)", "hsla(240, 100%, 50%, 0.5)", "hsl(0.5turn 50 50)",
	"hsl(none 0% 50%)", "hsl(calc(60 * 2) 50% 50%)", "hsl(-120 60% 40%)", "hsl(30 150% 50%)",
	"hwb(200 20% 30%)", "hwb(90deg 10 10 / 50%)", "hwb(0 60% 60%)",
	"lab(50 40 -20)", "lab(70% 20% 30%)", "lab(30 none 10 / 0.75)",
	"lch(60 40 120)", "lch(40% 30% 300deg)", "lch(70 -10 40)",
	"oklab(0.6 0.1 -0.1)", "oklab(60% 20% 10%)", "oklch(0.7 0.1 200)",
	"color(srgb 0.2 0.4 0.6)", "color(srgb-linear 0.2 0.4 0.6)", "color(display-p3 0.3 0.5 0.7)",
	"color(a98-rgb 0.5 0.4 0.3)", "color(prophoto-rgb 0.5 0.4 0.3)", "color(rec2020 0.5 0.4 0.3)",
	"color(xyz 0.2 0.3 0.4)", "color(xyz-d50 0.2 0.3 0.4)", "color(xyz-d65 0.2 0.3 0.4)",
	"color(srgb 50% 20% 10% / 0.5)", "color(srgb 1.5 -0.5 0.5)",
	"rgb(calc(255 / 2) calc(10 + 20) 0)", "rgb(calc(100% / 3) 50% 0%)", "rgba(calc(10 * 10), 50, 50, calc(0.5 + 0.25))",
	"rgb(min(300, 120) max(10, 20) clamp(0, 400, 255))", "rgb(10 20 30 / calc(25% * 2))",
	"oklch(calc(0.5 + 0.1) calc(0.1 * 2) calc(90deg * 2))", "lab(calc(25 * 2) calc(-10 * 3) round(17, 5))",
	"rgb(from red r g b)", "rgb(from red calc(r / 2) g b)", "rgb(from #336699 b g r / 0.5)",
	"rgb(from rgb(10 20 30 / 0.4) r g b / alpha)", "rgb(from #fc0 r 50% none)",
	"hsl(from blue calc(h + 120) s l)", "hsl(from rgb(200 100 50) h s calc(l * 0.5))",
	"lab(from #369 l a b)", "lch(from orange l c calc(h + 180))", "oklch(from teal calc(l + 0.1) c h)",
	"oklab(from green l calc(a * -1) b)", "hwb(from #808080 h w b)", "hwb(from #3c6 h calc(w + 20) b)",
	"color(from red srgb calc(r * 0.5) g b)", "color(from #369 display-p3 r g b)", "color(from #369 xyz x y z)",
	"rgb(from hsl(120 50% 50%) r g b / calc(alpha / 2))", "hsl(from white h s l)",
	"color-mix(in srgb, red, blue)", "color-mix(in srgb, red 30%, blue)", "color-mix(in oklch, red, blue)",
	"color-mix(in oklch longer hue, red, blue)", "color-mix(in hsl, red 20%, blue 20%)", "color-mix(in lab, white, black)",
	"color-mix(in srgb-linear, red, lime)", "color-mix(in xyz, #369 25%, #fc0)",
	"color-mix(in oklab, red 40%, transparent)",
	"color-mix(in hsl shorter hue, hsl(350 50% 50%), hsl(10 50% 50%))", "color-mix(in lch decreasing hue, red, blue)",
	"color-mix(in lch increasing hue, red, blue)", "color-mix(in oklch, white, blue)", "color-mix(in hwb, red, blue)",
	"color-mix(in display-p3, red 75%, blue)", "color-mix(in srgb, red 10%, blue 30%)",
	"color-mix(in srgb, rgb(from red r g b) 50%, color-mix(in lab, blue, green))",
	"color-mix(in srgb, currentcolor 50%, white)", "rgb(from currentcolor r g calc(b / 2))",
	"color-mix(in srgb, light-dark(red, blue), white)", "color-mix(in srgb, red 0%, blue 0%)", "rgb(10% 20% 30%)",
	"rgba(10%, 20%, 30%, 40%)", "rgb(from Canvas r g b)",
}

// refusedColours are colours both refuse.
//
//nolint:gochecknoglobals // a test's table
var refusedColours = []string{
	"rgb(10, 20 30)", "hsl(120, 50, 50)", "hsl(120 50% 50% 0.5)", "rgb(from red r g)",
	"rgb(from red x g b)", "rgb(calc(1px) 0 0)", "color(foo 0 0 0)",
	"color-mix(in foo, red, blue)", "color-mix(in srgb longer hue, red, blue)",
	"color-mix(in srgb, red -10%, blue)", "lab(from red l a)", "hwb(10, 20%, 30%)", "rgb(from red r, g, b)",
}

// aheadOfChrome are colours CSS Color 5 and the web-platform-tests take,
// which Chrome 158 still refuses: ui reads them
// (css/css-color/parsing/color-valid-color-mix-function.html).
//
//nolint:gochecknoglobals // a test's table
var aheadOfChrome = []string{
	"color-mix(in srgb, red)",
}

// TestColourFunctionsComputeAsInChrome has Chrome write the computed
// colour of each of colourFunctions into a canvas, eight bits a channel
// in sRGB, and compares ui's colour with it; and asks Chrome whether it
// reads each of refusedColours and aheadOfChrome.
func TestColourFunctionsComputeAsInChrome(t *testing.T) {
	d := usual.Document(embercss.CSS("body { color: rgb(0 128 255) }"))
	for _, c := range colourFunctions {
		d.Body().Append(ui.Div(embercss.Style("color: " + c)))
	}
	refused, _ := json.Marshal(refusedColours)
	ahead, _ := json.Marshal(aheadOfChrome)
	raw, err := uichrome.Eval(d, geom.V2(400, 300), `
const cv = document.createElement("canvas");
cv.width = cv.height = 1;
const cx = cv.getContext("2d", {willReadFrequently: true});
const px = c => {
	cx.clearRect(0, 0, 1, 1);
	cx.fillStyle = c;
	cx.fillRect(0, 0, 1, 1);
	return Array.from(cx.getImageData(0, 0, 1, 1).data);
};
return {
	Colours: [...document.body.children].filter(e => e.tagName == "DIV").map(e => px(getComputedStyle(e).color)),
	Refused: `+string(refused)+`.map(c => CSS.supports("color", c)),
	Ahead: `+string(ahead)+`.map(c => CSS.supports("color", c)),
};`)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Colours [][4]float64 `json:"Colours"`
		Refused []bool       `json:"Refused"`
		Ahead   []bool       `json:"Ahead"`
	}
	if err = json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, w := range d.Warnings() {
		t.Errorf("warning: %v", w)
	}
	d.Layout(geom.V2(400, 300))
	i := 0
	for _, n := range d.Body().Children() {
		if n.IsText() {
			continue
		}
		c := dom.Data(n).Style.Color
		s := c.SRGB()
		ours := [4]float64{float64(s[0]) * 255, float64(s[1]) * 255, float64(s[2]) * 255, float64(c.A) * 255}
		want := got.Colours[i]
		// The canvas keeps premultiplied bytes: a faint colour's channels
		// come back rounded to a step of 255/alpha.
		tol := 1.5 * 255 / max(want[3], 1)
		for k := range 4 {
			if k < 3 && ours[3] < 1 || math.Abs(ours[k]-want[k]) <= tol {
				continue
			}
			t.Errorf("%s: ember %v, Chrome %v", colourFunctions[i], round(ours), want)
			break
		}
		i++
	}
	for k, c := range refusedColours {
		_, warns := css.Parse("t.css", "p { color: "+c+" }")
		if got.Refused[k] || len(warns) == 0 {
			t.Errorf("%s: Chrome reads it %v, ui warns %v", c, got.Refused[k], warns)
		}
	}
	for k, c := range aheadOfChrome {
		_, warns := css.Parse("t.css", "p { color: "+c+" }")
		if len(warns) != 0 {
			t.Errorf("%s: ui warns %v", c, warns)
		}
		if got.Ahead[k] {
			t.Errorf("%s: Chrome reads it now, it belongs in colourFunctions", c)
		}
	}
}

func round(v [4]float64) [4]string {
	var out [4]string
	for i, x := range v {
		out[i] = strconv.FormatFloat(x, 'f', 1, 64)
	}
	return out
}

// TestMathFunctionsInTimesComputeAsInChrome compares durations and delays
// written with math functions, in the longhands and the shorthands, a
// negative duration clamped to 0.
func TestMathFunctionsInTimesComputeAsInChrome(t *testing.T) {
	times := []string{
		"transition: opacity calc(1s + 100ms) calc(-1 * 250ms)",
		"transition: opacity max(2s, 300ms * 10), color calc(1s / 4)",
		"transition: color 1s; transition-delay: clamp(0s, 5s, 2s)",
		"transition: opacity calc(0.5s - 1s)",
		"animation: spin calc(2 * 1.5s) linear calc(100ms * 3)",
		"animation-name: spin; animation-duration: round(1.26s, 0.1s); animation-delay: abs(-2s)",
		"animation: spin calc(1s - 2s)",
	}
	sheet := "@keyframes spin { to { opacity: 0 } }\n"
	d := usual.Document()
	for i, v := range times {
		sheet += ".t" + strconv.Itoa(i) + " { " + v + " }\n"
		d.Body().Append(ui.Div(ui.Class("t" + strconv.Itoa(i))))
	}
	embercss.AddSheet(d, sheet)
	matchChromeProps(t, d, map[string]func(*computed.Computed) string{
		"transition-duration": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return seconds(t.Duration) })
		},
		"transition-delay": func(s *computed.Computed) string {
			return transitionsCSS(s.Transitions, func(t computed.Transition) string { return seconds(t.Delay) })
		},
		"animation-duration": func(s *computed.Computed) string {
			return animationsCSS(s.Animations, func(a computed.Animation) string { return seconds(a.Duration) })
		},
		"animation-delay": func(s *computed.Computed) string {
			return animationsCSS(s.Animations, func(a computed.Animation) string { return seconds(a.Delay) })
		},
	}, 2)
}

// TestPercentagesInSignInALineHeightComputeAsInChrome compares a
// line-height whose sign() reads a percentage, of the font size as
// elsewhere in the line-height. Chrome 158 and older read it as of 100
// pixels there, and are not compared.
func TestPercentagesInSignInALineHeightComputeAsInChrome(t *testing.T) {
	version, err := uichrome.Version()
	if err != nil {
		t.Fatal(err)
	}
	if version < 159 {
		t.Skipf("Chrome %d reads a percentage in a line-height's sign() as of 100px", version)
	}

	values := []string{"calc(20px + 10px * sign(1% - 0.5px))", "calc(20px + 10px * sign(1% - 1.5px))",
		"calc(20px + 10px * sign(10% - 9px))",
		"calc(2 * sign(5% - 6px) + 3)", "calc(20px + 10px * sign(abs(-1%) - 0.5px))",
		"calc(10px * sign(1% - 1px) + 10px)", "max(150%, 10px * sign(2% - 1px))"}
	sheet := "body { font-size: 10px; } div { height: 4px; }\n"
	d := usual.Document()
	for i, v := range values {
		sheet += ".l" + strconv.Itoa(i) + " { line-height: " + v + " }\n"
		d.Body().Append(ui.Div(ui.Class("l" + strconv.Itoa(i))))
	}
	embercss.AddSheet(d, sheet)
	matchChromeProps(t, d, map[string]func(*computed.Computed) string{"line-height": compared["line-height"]}, 2)
}

// TestChromeDrawsTheLegacyGradientsAsTheirPlainOnes has Chrome draw each
// -webkit- gradient a sheet read as a browser's turns into a plain one
// beside that plain one, and finds both the same picture.
func TestChromeDrawsTheLegacyGradientsAsTheirPlainOnes(t *testing.T) {
	legacy := []string{"-webkit-linear-gradient(top, #f00, #00f)", "-webkit-linear-gradient(left, #f00, #00f 70%)",
		"-webkit-linear-gradient(30deg, #f00, #00f)", "-webkit-linear-gradient(-0.25turn, #f00, #00f)",
		"-webkit-linear-gradient(#f00, #00f)",
		"-webkit-radial-gradient(#f00, #00f)", "-webkit-radial-gradient(30% 40%, circle cover, #f00, #00f)",
		"-webkit-radial-gradient(left, ellipse contain, #f00, #00f)", "-webkit-radial-gradient(circle, #f00, #00f)",
		"-webkit-radial-gradient(center, closest-corner, #f00, #00f)"}
	var page strings.Builder
	page.WriteString(`<!DOCTYPE html><style>body { margin: 0; display: grid; grid-template-columns: 60px 60px;
		grid-auto-rows: 40px } div { width: 60px; height: 40px }</style>`)
	for _, l := range legacy {
		s, warns := css.Parse("t.css", "p { background-image: "+l+" }", css.Browser())
		if len(warns) > 0 || len(s.Rules) != 1 {
			t.Fatalf("%s: %v", l, warns)
		}
		written := css.DeclarationText(&s.Rules[0].Declarations()[0])
		plain := strings.TrimPrefix(written, "background-image: ")
		fmt.Fprintf(&page, `<div style="background-image: %s"></div><div style="background-image: %s"></div>`, l, plain)
	}
	out := t.TempDir() + "/shot.png"
	size := geom.V2(120, float32(40*len(legacy)))
	if err := uichrome.Screenshot([]byte(page.String()), size, out); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	for i, l := range legacy {
		worst := 0
		for y := i * 40; y < i*40+40; y++ {
			for x := range 60 {
				a, b := img.At(x, y), img.At(x+60, y)
				ar, ag, ab, _ := a.RGBA()
				br, bg, bb, _ := b.RGBA()
				worst = max(worst, diff(ar, br), diff(ag, bg), diff(ab, bb))
			}
		}
		if worst > 2 {
			t.Errorf("%s: drawn up to %d steps off its plain gradient", l, worst)
		}
	}
}

func diff(a, b uint32) int {
	d := int(a>>8) - int(b>>8)
	if d < 0 {
		return -d
	}
	return d
}

func animationsCSS(as []computed.Animation, f func(computed.Animation) string) string {
	if len(as) == 0 {
		return "0s"
	}
	parts := make([]string, len(as))
	for i, a := range as {
		parts[i] = f(a)
	}
	return strings.Join(parts, ", ")
}
