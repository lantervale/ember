package css //nolint:testpackage // tests the unexported value parsers (parseColor, parseDim, angle, duration)

import (
	"math"
	"reflect"
	"testing"

	"github.com/lantervale/ember/internal/values"
)

func valueOf(t *testing.T, src string) Component {
	t.Helper()
	decls, warns := ParseInline("--v: " + src)
	if len(warns) > 0 || len(decls) != 1 || len(sourceOf(&decls[0]).value()) != 1 {
		t.Fatalf("%q: %v %v", src, decls, warns)
	}
	return sourceOf(&decls[0]).value()[0]
}

// sum is the Dims added, as calc() reads a sum.
func sum(ds ...Dim) Dim {
	total := ds[0]
	for _, d := range ds[1:] {
		total, _ = total.Add(d, 1)
	}

	return total
}

func TestParseDim(t *testing.T) {
	cases := []struct {
		src  string
		want Dim
	}{
		{"12px", values.Pixels(12)},
		{"50%", values.Pct(50)},
		{"1.5em", values.Ems(1.5)},
		{"2rem", values.Rems(2)},
		{"1fr", values.Flexes(1)},
		{"12pt", values.Pixels(16)},
		{"2pc", values.Pixels(32)},
		{"0.5IN", values.Pixels(48)},
		{"calc(1in + 3pt)", values.Pixels(100)},
		{"3", Dim{Num: 3}},
		{"calc(100% - 2rem)", sum(values.Pct(100), values.Rems(-2))},
		{"calc(4px * 3 + 1em / 2)", sum(values.Pixels(12), values.Ems(0.5))},
		{"calc(2 * (10px + 5%))", sum(values.Pixels(20), values.Pct(10))},
		{"calc(calc(1px + 1px) * 2)", values.Pixels(4)},
		{"calc(1 + 2 * 3)", Dim{Num: 7}},
	}
	for _, c := range cases {
		got, err := parseDim(valueOf(t, c.src))
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %+v, %v; want %+v", c.src, got, err, c.want)
		}
	}
}

func TestParseDimErrors(t *testing.T) {
	for _, src := range []string{"12vx", "calc(1px+2px)", "calc(1px + 2)", "calc(2px * 3px)",
		"calc(1fr + 1px)", "calc()", "calc(1px 2px)", "red", "min(1px, 2)"} {
		if _, err := parseDim(valueOf(t, src)); err == nil {
			t.Errorf("%q: no error", src)
		}
	}
}

func TestDimResolve(t *testing.T) {
	d, _ := parseDim(valueOf(t, "calc(100% - 2rem + 1em)"))
	if got := d.Absolute(&Units{Em: 10, Rem: 16}).Resolve(200); got != 200-32+10 {
		t.Errorf("got %v", got)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.002 }

func TestParseColor(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"#f00", "rgb(255, 0, 0)"},
		{"#ff000080", "rgba(255, 0, 0, 0.502)"},
		{"#0f08", "rgba(0, 255, 0, 0.533)"},
		{"#f7efdd", "rgb(247, 239, 221)"},
		{"transparent", "rgba(0, 0, 0, 0)"},
		{"red", "rgb(255, 0, 0)"},
		{"RebeccaPurple", "rgb(102, 51, 153)"},
		{"lightgoldenrodyellow", "rgb(250, 250, 210)"},
		{"rgb(255, 128, 0)", "rgb(255, 128, 0)"},
		{"rgba(255, 128, 0, 0.5)", "rgba(255, 128, 0, 0.5)"},
		{"rgb(100%, 50%, 0%)", "rgb(255, 128, 0)"},
		{"rgb(255 128 0 / 25%)", "rgba(255, 128, 0, 0.25)"},
		{"rgb(300 -5 none)", "rgb(255, 0, 0)"},
		{"oklch(62.8% 0.2577 29.23)", "rgb(255, 0, 0)"},
		{"oklch(1 0 0)", "rgb(255, 255, 255)"},
		{"oklch(0 0 0 / 0.5)", "rgba(0, 0, 0, 0.5)"},
		{"oklch(0.5198 0.1769 142.5deg)", "rgb(0, 128, 0)"},
		{"hsl(120 100% 25%)", "rgb(0, 128, 0)"},
		{"hsla(240, 100%, 50%, 0.5)", "rgba(0, 0, 255, 0.5)"},
		{"hwb(0 60% 60%)", "rgb(128, 128, 128)"},
		{"hwb(120 30% 50%)", "rgb(77, 128, 77)"},
		{"hwb(320deg 30% 40%)", "rgb(153, 77, 128)"},
		{"hsl(120 30% 50%)", "rgb(89, 166, 89)"},
		{"lab(50 40 -20)", "rgb(171, 90, 154)"},
		{"color(srgb 0.2 0.4 0.6)", "rgb(51, 102, 153)"},
		{"color(display-p3 0.3 0.5 0.7)", "rgb(57, 129, 183)"},
		{"color(display-p3-linear 1 1 1)", "rgb(255, 255, 255)"},
		{"color(display-p3-linear 0.2 0.2 0.2)", "rgb(124, 124, 124)"},
		{"rgb(calc(255 / 2) calc(10 + 20) 0)", "rgb(128, 30, 0)"},
		{"hsl(calc(0 / 0) 100% 50%)", "rgb(255, 0, 0)"},
		{"hsl(calc(infinity) 100% 50%)", "rgb(255, 0, 0)"},
		{"hsl(calc(-infinity) 100% 50%)", "rgb(255, 0, 0)"},
		{"hwb(calc(infinity) 20% 10%)", "rgb(230, 51, 51)"},
		{"hsl(90 50% 50% / calc(0 / 0))", "rgba(128, 191, 64, 0)"},
		{"hwb(calc(0 / 0) 20% 10%)", "rgb(230, 51, 51)"},
		{"hwb(90 20% 10% / calc(0 / 0))", "rgba(140, 230, 51, 0)"},
		{"rgba(0, 0, 0, calc(0 / 0))", "rgba(0, 0, 0, 0)"},
		{"rgb(from #336699 b g r / 0.5)", "rgba(153, 102, 51, 0.5)"},
		{"hsl(from blue calc(h + 120) s l)", "rgb(255, 0, 0)"},
		{"color-mix(in srgb, red 30%, blue)", "rgb(77, 0, 179)"},
		{"color-mix(in oklch longer hue, red, blue)", "rgb(0, 147, 0)"},
		{"color-mix(in srgb, red 10%, blue 30%)", "rgba(64, 0, 191, 0.4)"},
		{"color-mix(red, red)", "rgb(255, 0, 0)"},
		{"color-mix(in srgb, red)", "rgb(255, 0, 0)"},
		{"color-mix(in srgb, red, blue, lime)", "rgb(85, 85, 85)"},
		{"color-mix(in srgb, red 50%, blue 50%, lime 50%)", "rgb(85, 85, 85)"},
		{"color-mix(in srgb, red 50%, blue, lime)", "rgb(128, 64, 64)"},
		{"color-mix(in srgb, red 20%, blue 20%)", "rgba(128, 0, 128, 0.4)"},
	}
	for _, c := range cases {
		got, err := parseColor(valueOf(t, c.src))
		if err != nil || rgbText(got) != c.want {
			t.Errorf("%q: got %v, %v; want %s", c.src, got, err, c.want)
		}
	}
}

func TestParseColorErrors(t *testing.T) {
	for _, src := range []string{"reddish", "#12", "#ggg", "rgb(1, 2)", "rgb(1 2 3 4)", "rgb(1, 2%, 3)", "rgb(1 2, 3)",
		"oklch(1, 0, 0)", "hsl(0, 0, 0)", "hwb(0, 0%, 0%)", "rgb(from red r g)", "color(foo 1 1 1)",
		"color-mix(in srgb)", "color-mix()", "alpha(from red)", "color-mix(in srgb longer hue, red, blue)", "12px"} {
		if _, err := parseColor(valueOf(t, src)); err == nil {
			t.Errorf("%q: no error", src)
		}
	}
}

func TestAngleAndDuration(t *testing.T) {
	if a, _ := angle(valueOf(t, "0.5turn")); a != 180 {
		t.Errorf("turn: %v", a)
	}
	if a, _ := angle(valueOf(t, "3.14159265rad")); !near(a, 180) {
		t.Errorf("rad: %v", a)
	}
	if d, _ := duration(valueOf(t, "150ms")); d != 0.15 {
		t.Errorf("ms: %v", d)
	}
	if d, _ := duration(valueOf(t, "calc(1s + 100ms)")); !near(d, 1.1) {
		t.Errorf("calc(): %v", d)
	}
	if d, _ := duration(valueOf(t, "max(2s, 300ms * 10)")); !near(d, 3) {
		t.Errorf("max(): %v", d)
	}
	for _, src := range []string{"3", "calc(1s + 1px)", "calc(1s * 1s)"} {
		if _, err := duration(valueOf(t, src)); err == nil {
			t.Errorf("%s accepted as a duration", src)
		}
	}
	if _, err := duration(valueOf(t, "3")); err == nil {
		t.Error("unitless duration accepted")
	}
}

func TestColorLayersBlendsItsColoursTheFirstOnTop(t *testing.T) {
	cases := []struct{ src, want string }{
		{"color-layers(red)", "rgb(255, 0, 0)"},
		{"color-layers(rgba(255, 0, 0, 0.5), blue)", "rgb(128, 0, 128)"},
		{"color-layers(normal, rgba(255, 0, 0, 0.5), blue)", "rgb(128, 0, 128)"},
		{"color-layers(multiply, red, rgb(128, 128, 128))", "rgb(128, 0, 0)"},
		{"color-layers(screen, rgba(0, 0, 0, 0), white)", "rgb(255, 255, 255)"},
	}
	for _, c := range cases {
		got, err := parseColor(valueOf(t, c.src))
		if err != nil || rgbText(got) != c.want {
			t.Errorf("%q: got %v, %v; want %s", c.src, got, err, c.want)
		}
	}
}

func TestColorLayersIsWrittenWithoutItsNormalMode(t *testing.T) {
	cases := map[string]string{
		"color: color-layers(normal, red, blue)":   "color-layers(red, blue)",
		"color: color-layers(multiply, red, blue)": "color-layers(multiply, red, blue)",
		"color: color-layers(red)":                 "color-layers(red)",
	}
	for declaration, want := range cases {
		decls, warns := ParseInline(declaration, Browser())
		if len(warns) > 0 || len(decls) != 1 {
			t.Errorf("%s: %v", declaration, warns)
			continue
		}
		if got := SpecifiedOf(decls[0]); got != want {
			t.Errorf("%s: got %q, want %q", declaration, got, want)
		}
	}
}
