package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// layerValues are values of each longhand of a background's and a mask's
// layers, but for their images.
//
//nolint:gochecknoglobals // a test corpus
var layerValues = map[string][]string{
	propBackgroundSize: {
		"auto", "cover", "CONTAIN", "10px", "50% auto", "auto 2em", "calc(10% + 1em) 3vw, cover", "min(10%, 5px) 0",
	},
	propBackgroundRepeat:     {"repeat", "repeat-x", "REPEAT-Y", "space round, no-repeat"},
	propBackgroundAttachment: {"scroll", "FIXED, local"},
	propBackgroundOrigin:     {"padding-box", "border-box, CONTENT-BOX"},
	propBackgroundClip:       {"border-box", "text, padding-box, content-box"},
	propBackgroundBlend:      {"normal", "MULTIPLY, screen"},
	propBackgroundPositionX:  {"left", "center", "RIGHT", "x-end 10%", "right 10px, 2em", "calc(50% - 1em)"},
	propBackgroundPositionY:  {"top", "center", "bottom 1em", "y-start", "10%, y-end"},
	propMaskSize:             {"auto", "cover, 10px 20%"},
	propMaskRepeat:           {"repeat", "round space, repeat-x"},
	propMaskOrigin:           {"border-box", "fill-box, stroke-box, view-box"},
	propMaskClip:             {"no-clip", "padding-box, content-box"},
	propMaskMode:             {"match-source", "alpha, LUMINANCE"},
	propMaskComposite:        {"add", "subtract, intersect, exclude"},
	propMaskPositionX:        {"left", "right 1em, 10%"},
	propMaskPositionY:        {"bottom", "top 1em, center"},
}

func layersContext() *ctx {
	return &ctx{
		c:      initialStyle(),
		parent: initialStyle(),
		env:    &measures{width: 400, height: 300},
		em:     10,
		rem:    16,
		sized:  true,
		lined:  true,
	}
}

func TestLayersPlacedFromTheirValueAreThoseSetFromTheirText(t *testing.T) {
	require.Len(t, layerValues, len(layerProps()), "every longhand has values here")

	for name, texts := range layerValues {
		for _, text := range texts {
			t.Run(name+": "+text, func(t *testing.T) {
				longhand := layerProps()[name]
				tokens := items(componentsOf(text))
				fromText, fromValue := layersContext(), layersContext()

				longhand.readAndPlace(fromText, tokens)
				value, ok := longhand.read(tokens)
				require.True(t, ok)
				longhand.place(fromValue, value)

				assert.Equal(t, fromText.c, fromValue.c)
				assert.NotEqual(t, layersContext().c, fromValue.c, "the list is stored")
			})
		}
	}
}

func TestALayersEndEdgeKeepsItsOffset(t *testing.T) {
	read, ok := readAxisPosition(items(componentsOf("right 2em")))
	require.True(t, ok)

	assert.Equal(t, specifiedAxisPosition{
		Offset:  values.NewSize(computed.Fixed, values.Ems(2)),
		FromEnd: true,
	}, read)
	assert.Equal(t, computed.BackgroundPosition{X: computed.Px(20), FromRight: true}, layersContext().resolveAlongX(read))
	assert.Equal(t, computed.BackgroundPosition{Y: computed.Px(20), FromBottom: true}, layersContext().resolveAlongY(read))
}

func TestALayerThatIsNoneOfItsWordsReadsAsNothing(t *testing.T) {
	for name, text := range map[string]string{
		propBackgroundSize:       "",
		propBackgroundRepeat:     "repeat nope",
		propBackgroundAttachment: "fixed, nope",
		propMaskMode:             "",
	} {
		_, ok := layerProps()[name].read(items(componentsOf(text)))

		assert.False(t, ok, name)
	}
}
