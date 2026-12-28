package css

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// pageElement answers the writer of an image's text as an element of a page
// would, with nothing of the engine: its font's size, its colour, its scheme
// and its sheet's origin.
type pageElement struct {
	em     float64
	colour color.Color
	dark   bool
	origin *rules.Origin
}

func (e pageElement) Absolute(d values.Dim) values.Dim {
	units := values.Units{Em: e.em, Rem: 16}

	return d.Absolute(&units)
}

func (e pageElement) Length(s values.Size) computed.Length {
	px := s.Px() + s.Em()*e.em + s.Rem()*16
	percent, isPercent := s.Percent()

	return computed.Length{
		Kind:      s.Kind(),
		Px:        float32(px),
		Percent:   float32(percent),
		IsPercent: isPercent,
	}
}

func (e pageElement) Filters([]values.Filter) []computed.Filter { return nil }

func (e pageElement) CurrentColor() color.Color { return e.colour }

func (e pageElement) Dark() bool { return e.dark }

func (e pageElement) Origin() *rules.Origin { return e.origin }

// The writer of an image's text asks the element four things and the engine
// nothing: its colour for currentcolor, its scheme for light-dark(), its units
// for an em and an angle, its sheet's origin for a relative address.
func TestAnImagesTextIsWrittenFromTheElementsAnswersAlone(t *testing.T) {
	t.Parallel()
	sheet, err := url.Parse("https://example.test/styles/page.css")
	require.NoError(t, err)
	light := pageElement{em: 10, colour: color.Red, origin: rules.AtAddress(sheet)}
	dark := light
	dark.dark = true
	dark.colour = color.RGB(0, 1, 0)

	tests := map[string]struct {
		on    pageElement
		image string
		want  string
	}{
		"currentcolor and a light-dark() stop at an em, in the light": {
			light,
			"linear-gradient(currentcolor, light-dark(red, blue) 1em)",
			"linear-gradient(#ff0000, #ff0000 10px)",
		},
		"the same in the dark, the element's colour green": {
			dark,
			"linear-gradient(currentcolor, light-dark(red, blue) 1em)",
			"linear-gradient(#00ff00, #0000ff 10px)",
		},
		"an angle in the element's units": {
			light,
			"conic-gradient(from 0.25turn, red, blue)",
			"conic-gradient(from 90deg, #ff0000, #0000ff)",
		},
		"a cross-fade's share": {
			light,
			"cross-fade(red 30%, blue)",
			"cross-fade(#ff0000 30%, #0000ff)",
		},
		"a relative address against the sheet's": {
			light,
			`image("pic.png", red)`,
			`image(url("https://example.test/styles/pic.png"), #ff0000)`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := mustImage(t, test.image)
			if test.on.dark && s.Dark != nil {
				// the engine hands the writer the scheme's reading (schemed)
				s = *s.Dark
			}

			assert.Equal(t, test.want, imageTextOf(test.on, s))
		})
	}
}
