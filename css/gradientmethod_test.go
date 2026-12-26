package css //nolint:testpackage // reads the package's specified forms

import "testing"

func TestAGradientsSpecifiedFormPutsItsMethodAfterItsWords(t *testing.T) {
	for in, want := range map[string]string{
		"linear-gradient(in lab 30deg, red, blue)":                 "linear-gradient(30deg in lab, red, blue)",
		"linear-gradient(in srgb, red, blue)":                      "linear-gradient(red, blue)",
		"linear-gradient(in oklab, color(srgb 1 0 0), blue)":       "linear-gradient(color(srgb 1 0 0), blue)",
		"linear-gradient(in srgb, color(srgb 1 0 0), blue)":        "linear-gradient(in srgb, color(srgb 1 0 0), blue)",
		"radial-gradient(ellipse 50% 40em in xyz, red, blue)":      "radial-gradient(50% 40em in xyz-d65, red, blue)",
		"conic-gradient(in hsl shorter hue from 30deg, red, blue)": "conic-gradient(from 30deg in hsl, red, blue)",
		"conic-gradient(at left 10px top 50em in lch longer hue, red, 50%, blue)": "conic-gradient(" +
			"at left 10px top 50em in lch longer hue, red, 50%, blue)",
	} {
		got := Specified("background-image", componentsOf(in))

		if got != want {
			t.Errorf("%s:\n %q, want\n %q", in, got, want)
		}
	}
}

func TestAGradientWithAMethodSizesAndHintsIsKept(t *testing.T) {
	for _, in := range []string{
		"linear-gradient(in lab 30deg, red, blue)", "radial-gradient(50px in oklch decreasing hue, red, blue)",
		"radial-gradient(ellipse 50% 40em, red, blue)", "linear-gradient(red, 50%, blue)",
		"conic-gradient(in hwb, red, blue)",
	} {
		_, warns := Parse("t.css", "div { background-image: "+in+" }")
		if len(warns) != 0 {
			t.Errorf("%s: %v", in, warns)
		}
	}
}

func TestAGradientRefusesWhatChromeDoes(t *testing.T) {
	for _, in := range []string{
		"linear-gradient(in lab in lab, red, blue)", "linear-gradient(in nowhere, red, blue)",
		"linear-gradient(in lab longer hue, red, blue)", "linear-gradient(30deg in lab 1px, red, blue)",
		"linear-gradient(red, 50%, 50%, blue)", "linear-gradient(50%, red, blue)", "linear-gradient(red, blue, 50%)",
	} {
		_, warns := Parse("t.css", "div { background-image: "+in+" }")
		if len(warns) != 1 {
			t.Errorf("%s: warnings %v, want one", in, warns)
		}
	}
}
