package cascade

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

func TestTheEngineHoldsAHalfOfEveryLonghand(t *testing.T) {
	t.Parallel()

	assert.ElementsMatch(t, properties.Order, slices.Collect(maps.Keys(engineProps)))
	for name, p := range engineProps {
		assert.NotNil(t, p.inherit, "%s is inherited", name)
		assert.NotNil(t, p.place, "%s is placed", name)
		assert.NotNil(t, p.settle, "%s settles a late value", name)
	}
}

// A longhand kept in several fields has no one value for its language to write.
func TestALonghandOfSeveralFieldsHasNoOneValue(t *testing.T) {
	t.Parallel()
	style := computed.Blank()
	style.Size.Width = computed.Px(12)

	assert.Nil(t, engineProps["display"].value)
	assert.Equal(t, computed.Px(12), engineProps["width"].value(style))
}

func TestADescribedLonghandResolvesThenStoresWhatItIsGiven(t *testing.T) {
	t.Parallel()
	tens := described[int, int]{
		resolve: func(_ *ctx, n int) int { return n * 10 },
		store:   func(c *computed.Computed) *int { return &c.ZIndex },
		how:     flips[int](),
	}
	p := tens.engine()
	x := &ctx{c: computed.Blank()}

	p.place(x, 3)

	assert.Equal(t, 30, x.c.ZIndex)
	assert.Equal(t, 30, p.value(x.c))
	assert.PanicsWithValue(t, "css: a string placed on a longhand reading int", func() { p.place(x, "3") })
}

func TestADescribedKeywordIsStoredAsItIs(t *testing.T) {
	t.Parallel()
	sizing := func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing }
	p := describedKeyword(sizing).engine()
	x := &ctx{c: computed.Blank()}

	p.place(x, computed.BorderBox)

	assert.Equal(t, computed.BorderBox, x.c.BoxSizing)
	assert.Equal(t, computed.BorderBox, p.value(x.c))
}

func TestLayersAreResolvedOneByOneOnTheElement(t *testing.T) {
	t.Parallel()
	sizes := func(c *computed.Computed) *[]computed.BackgroundSize { return &c.BackgroundSizes }
	p := sizeLayers(sizes).engine()
	x := &ctx{c: initialStyle(), em: 10}

	p.place(x, []values.LayerSize{
		{Scale: computed.ScaleCover},
		{Width: values.NewSize(computed.Fixed, values.Ems(2))},
		{Width: values.NewSize(computed.Fixed, values.Pct(50))},
	})

	assert.Equal(t, []computed.BackgroundSize{
		{Scale: computed.ScaleCover},
		{Width: computed.Px(20)},
		{Width: percentLength(50)},
	}, x.c.BackgroundSizes)
	assert.PanicsWithValue(t,
		"css: a string placed on a longhand reading []values.LayerSize",
		func() { p.place(x, "cover") },
	)
}

// Layers that need nothing of the element are stored as they are and flip
// halfway, whatever the list's length.
func TestStillLayersAreStoredAsTheyAre(t *testing.T) {
	t.Parallel()
	modes := func(c *computed.Computed) *[]computed.MaskMode { return &c.OwnRare().MaskModes }
	p := stillLayers(modes).engine()
	x := &ctx{c: initialStyle()}

	p.place(x, []computed.MaskMode{computed.MaskAlpha, computed.MaskLuminance})

	assert.Equal(t, []computed.MaskMode{computed.MaskAlpha, computed.MaskLuminance}, x.c.OwnRare().MaskModes)
	assert.Equal(t, discrete, p.anim.kind)
}
