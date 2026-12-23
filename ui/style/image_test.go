package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/values"
	"github.com/lantervale/ember/ui/style"
)

func TestAPictureIsAnImageByItsAddressAndNoImageIsNone(t *testing.T) {
	t.Parallel()

	picture := style.Picture("a.png")

	assert.Equal(t, values.ImageAddress, picture.Kind)
	assert.Equal(t, "a.png", picture.Address)
	assert.Equal(t, values.ImageNone, style.NoImage.Kind)
	assert.Equal(t, values.Image{}, style.NoImage)
}

func TestALayeredPropertyTakesOnePictureOrItsLayers(t *testing.T) {
	t.Parallel()
	a, b := style.Picture("a.png"), style.Picture("b.png")

	one := style.BackgroundImage(a)
	layers := style.MaskImage(style.Layers(a, style.NoImage, b))

	assert.Equal(t, "background-image", one.Name())
	specified, read := one.Specified()
	require.True(t, read)
	assert.Equal(t, []style.Image{a}, specified)

	assert.Equal(t, "mask-image", layers.Name())
	specified, read = layers.Specified()
	require.True(t, read)
	assert.Equal(t, []style.Image{a, style.NoImage, b}, specified)
}

func TestASinglePicturePropertyTakesAPicture(t *testing.T) {
	t.Parallel()
	a := style.Picture("a.png")

	for name, d := range map[string]style.Declaration{
		"border-image-source": style.BorderImageSource(a),
		"mask-border-source":  style.MaskBorderSource(a),
		"list-style-image":    style.ListStyleImage(a),
	} {
		assert.Equal(t, name, d.Name())
		specified, read := d.Specified()
		require.True(t, read, name)
		assert.Equal(t, a, specified, name)
		assert.Equal(t, style.NoKeyword, d.Keyword(), name)
		assert.Nil(t, d.Late(), name)
	}
}

func TestAnImagePropertyTakesAKeywordOrALateValue(t *testing.T) {
	t.Parallel()
	late := &style.Late[[]style.Image]{
		For: func(style.Element) (style.Value[[]style.Image], bool) {
			return style.Value[[]style.Image]{Specified: style.Layers(style.Picture("a.png"))}, true
		},
	}

	inherited := style.BackgroundImage(style.Inherit)
	settled := style.BackgroundImage(late)
	single := style.ListStyleImage(style.Initial)

	assert.Equal(t, style.Inherit, inherited.Keyword())
	_, read := inherited.Specified()
	assert.False(t, read)
	assert.Same(t, late, settled.Late())
	assert.Equal(t, style.Initial, single.Keyword())
}

func TestNoLayersIsNoImageAndLayersAreTheCallersCopy(t *testing.T) {
	t.Parallel()
	own := []style.Image{style.Picture("a.png")}

	empty := style.BackgroundImage(style.Layers())
	layers := style.Layers(own...)
	own[0] = style.NoImage

	specified, read := empty.Specified()
	require.True(t, read)
	assert.Equal(t, []style.Image{style.NoImage}, specified)
	assert.Equal(t, []style.Image{style.Picture("a.png")}, layers)
}
