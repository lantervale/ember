package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// A picture given from Go is written as a declaration's text where it can
// be said, none and url() among them; a tree it cannot say writes "".
func TestAPictureWrittenInGoHasItsDeclarationText(t *testing.T) {
	t.Parallel()
	a, b := style.Picture("a.png"), style.Picture(`b "c".png`)
	conic := values.Image{
		Kind: values.ImageGradient,
		Gradient: &values.Gradient{
			Kind:  computed.ConicGradient,
			Stops: []values.Stop{{}, {}},
		},
	}

	for _, c := range []struct {
		want string
		d    style.Declaration
	}{
		{`url("a.png")`, style.BackgroundImage(a)},
		{`url("a.png"), none, url("b \"c\".png")`, style.MaskImage(style.Layers(a, style.NoImage, b))},
		{`none`, style.BorderImageSource(style.NoImage)},
		{`url("b \"c\".png")`, style.ListStyleImage(b)},
		{``, style.BackgroundImage(conic)},
		{`none`, style.MaskImage(style.Layers())},
		{`url("a\a b\d c\c d.svg")`, style.BackgroundImage(style.Picture("a\nb\rc\fd.svg"))},
	} {
		sheet, warns := cascade.SheetOf("go", style.Rule(selector.Class("item"), c.d))
		require.Empty(t, warns)
		require.Len(t, sheet.Rules, 1)
		decls := sheet.Rules[0].Declarations()
		require.Len(t, decls, 1)

		assert.Equal(t, c.want, typedValueText(&decls[0]), c.d.Name())
	}
}

func TestAGradientWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"linear-gradient(red, currentcolor)": "linear-gradient(red, currentcolor)",
		"linear-gradient(to bottom, #ddd, #eee 20%, #ddd)": "linear-gradient(rgb(221, 221, 221), " +
			"rgb(238, 238, 238) 20%, rgb(221, 221, 221))",
		"linear-gradient(to left, red 0, red 12px)": "linear-gradient(to left, red 0px, red 12px)",
		"linear-gradient(0.125turn, red, red)":      "linear-gradient(45deg, red, red)",
		"linear-gradient(to top left, red, red)":    "linear-gradient(to left top, red, red)",
		"linear-gradient(to right in oklch longer hue, red, red)": "linear-gradient(to right " +
			"in oklch longer hue, red, red)",
		"linear-gradient(in srgb, red, red)":      "linear-gradient(in srgb, red, red)",
		"linear-gradient(red, 20%, red)":          "linear-gradient(red, 20%, red)",
		"radial-gradient(red, red)":               "radial-gradient(red, red)",
		"radial-gradient(circle, red, red)":       "radial-gradient(circle, red, red)",
		"radial-gradient(closest-side, red, red)": "radial-gradient(closest-side, red, red)",
		"radial-gradient(at left, red, red)":      "radial-gradient(at 0% 50%, red, red)",
		"radial-gradient(circle farthest-side at right 10px bottom 20%, red, red)": "radial-gradient(" +
			"circle farthest-side at right 10px bottom 20%, red, red)",
		"radial-gradient(9px 9px, red, red)":    "radial-gradient(9px 9px, red, red)",
		"radial-gradient(circle 2em, red, red)": "radial-gradient(circle 2em, red, red)",
		"conic-gradient(red, 0.25turn, red)":    "conic-gradient(red, 90deg, red)",
		"conic-gradient(red, red)":              "conic-gradient(red, red)",
		"conic-gradient(from 0.25turn at 10px 20%, red 25%, red 0.5turn)": "conic-gradient(" +
			"from 90deg at 10px 20%, red 25%, red 180deg)",
		"conic-gradient(in hsl, red, red)": "conic-gradient(in hsl, red, red)",
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			image := languageProps["background-image"]
			value, ok := image.read(componentsOf(source))
			require.True(t, ok)

			assert.Equal(t, want, image.write(value))
		})
	}
}
