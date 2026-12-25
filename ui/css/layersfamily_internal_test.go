package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// layerForms are the values one longhand is given and the list each must be.
type layerForms[T any] struct {
	stored func(*computed.Computed) []T
	forms  map[string][]T
}

func (l layerForms[T]) check(t *testing.T, property string) {
	t.Helper()
	require.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)

	on := cascade.Element{Media: Media{Width: 400, Height: 300}}
	for value, want := range l.forms {
		style := resolvedOn(t, on, "font-size: 10px; "+property+": "+value)

		assert.Equal(t, want, l.stored(style), "%s: %s", property, value)
		assert.Equal(t, want, l.stored(inheriting(t, style, property)), "%s: %s, inherited", property, value)
	}
}

func TestEverySizeOfALayerIsResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	cover := computed.BackgroundSize{Scale: computed.ScaleCover}
	contain := computed.BackgroundSize{Scale: computed.ScaleContain}
	tenAndOneEm := computed.Length{
		Kind:      computed.Fixed,
		Px:        10,
		Percent:   10,
		IsPercent: true,
	}

	layerForms[computed.BackgroundSize]{
		stored: func(c *computed.Computed) []computed.BackgroundSize { return c.BackgroundSizes },
		forms: map[string][]computed.BackgroundSize{
			"auto":     {{}},
			"cover":    {cover},
			"CONTAIN":  {contain},
			"10px":     {{Width: computed.Px(10)}},
			"50% auto": {{Width: pct(50)}},
			"auto 2em": {{Height: computed.Px(20)}},
			"calc(10% + 1em) 3vw, cover": {
				{Width: tenAndOneEm, Height: computed.Px(12)},
				cover,
			},
		},
	}.check(t, computed.PropBackgroundSize)

	layerForms[computed.BackgroundSize]{
		stored: func(c *computed.Computed) []computed.BackgroundSize { return c.OwnRare().MaskSizes },
		forms: map[string][]computed.BackgroundSize{
			"auto":           {{}},
			"cover, 1em 20%": {cover, {Width: computed.Px(10), Height: pct(20)}},
		},
	}.check(t, computed.PropMaskSize)
}

func TestEveryPositionOfALayerKeepsItsEdge(t *testing.T) {
	t.Parallel()
	fromLeft := func(x computed.Length) computed.BackgroundPosition { return computed.BackgroundPosition{X: x} }
	fromRight := func(x computed.Length) computed.BackgroundPosition {
		return computed.BackgroundPosition{X: x, FromRight: true}
	}
	fromTop := func(y computed.Length) computed.BackgroundPosition { return computed.BackgroundPosition{Y: y} }
	fromBottom := func(y computed.Length) computed.BackgroundPosition {
		return computed.BackgroundPosition{Y: y, FromBottom: true}
	}
	halfLessOneEm := computed.Length{
		Kind:      computed.Fixed,
		Px:        -10,
		Percent:   50,
		IsPercent: true,
	}

	layerForms[computed.BackgroundPosition]{
		stored: func(c *computed.Computed) []computed.BackgroundPosition { return c.BackgroundPositionsX },
		forms: map[string][]computed.BackgroundPosition{
			"left":            {fromLeft(pct(0))},
			"center":          {fromLeft(pct(50))},
			"RIGHT":           {fromLeft(pct(100))},
			"x-end 10%":       {fromRight(pct(10))},
			"right 10px, 2em": {fromRight(computed.Px(10)), fromLeft(computed.Px(20))},
			"calc(50% - 1em)": {fromLeft(halfLessOneEm)},
		},
	}.check(t, computed.PropBackgroundPositionX)

	layerForms[computed.BackgroundPosition]{
		stored: func(c *computed.Computed) []computed.BackgroundPosition { return c.BackgroundPositionsY },
		forms: map[string][]computed.BackgroundPosition{
			"top":        {fromTop(pct(0))},
			"center":     {fromTop(pct(50))},
			"bottom 1em": {fromBottom(computed.Px(10))},
			"y-start":    {fromTop(pct(0))},
			"10%, y-end": {fromTop(pct(10)), fromTop(pct(100))},
		},
	}.check(t, computed.PropBackgroundPositionY)

	layerForms[computed.BackgroundPosition]{
		stored: func(c *computed.Computed) []computed.BackgroundPosition { return c.OwnRare().MaskPositionsX },
		forms: map[string][]computed.BackgroundPosition{
			"center":         {fromLeft(pct(50))},
			"right 1em, 10%": {fromRight(computed.Px(10)), fromLeft(pct(10))},
		},
	}.check(t, computed.PropMaskPositionX)

	layerForms[computed.BackgroundPosition]{
		stored: func(c *computed.Computed) []computed.BackgroundPosition { return c.OwnRare().MaskPositionsY },
		forms: map[string][]computed.BackgroundPosition{
			"bottom":          {fromTop(pct(100))},
			"top 1em, center": {fromTop(computed.Px(10)), fromTop(pct(50))},
		},
	}.check(t, computed.PropMaskPositionY)
}

func TestEveryTilingOfALayerIsStoredAsRead(t *testing.T) {
	t.Parallel()
	alongX := computed.BackgroundRepeat{X: computed.TileRepeat, Y: computed.TileNoRepeat}
	alongY := computed.BackgroundRepeat{X: computed.TileNoRepeat, Y: computed.TileRepeat}

	layerForms[computed.BackgroundRepeat]{
		stored: func(c *computed.Computed) []computed.BackgroundRepeat { return c.BackgroundRepeats },
		forms: map[string][]computed.BackgroundRepeat{
			"repeat":                 {{}},
			"repeat-x":               {alongX},
			"REPEAT-Y":               {alongY},
			"space round, no-repeat": {{X: computed.TileSpace, Y: computed.TileRound}, computed.NoRepeat},
		},
	}.check(t, computed.PropBackgroundRepeat)

	layerForms[computed.BackgroundRepeat]{
		stored: func(c *computed.Computed) []computed.BackgroundRepeat { return c.OwnRare().MaskRepeats },
		forms: map[string][]computed.BackgroundRepeat{
			"repeat":                {{}},
			"round space, repeat-x": {{X: computed.TileRound, Y: computed.TileSpace}, alongX},
		},
	}.check(t, computed.PropMaskRepeat)
}

func TestEveryBoxOfALayerIsStoredAsRead(t *testing.T) {
	t.Parallel()

	layerForms[computed.BackgroundBox]{
		stored: func(c *computed.Computed) []computed.BackgroundBox { return c.BackgroundOrigins },
		forms: map[string][]computed.BackgroundBox{
			"padding-box":             {computed.InitialBox},
			"border-box, CONTENT-BOX": {computed.UnderBorder, computed.UnderContent},
		},
	}.check(t, computed.PropBackgroundOrigin)

	layerForms[computed.BackgroundBox]{
		stored: func(c *computed.Computed) []computed.BackgroundBox { return c.BackgroundClips },
		forms: map[string][]computed.BackgroundBox{
			"border-box":                     {computed.InitialBox},
			"text, padding-box, content-box": {computed.UnderText, computed.UnderPadding, computed.UnderContent},
		},
	}.check(t, computed.PropBackgroundClip)

	layerForms[computed.BackgroundBox]{
		stored: func(c *computed.Computed) []computed.BackgroundBox { return c.OwnRare().MaskOrigins },
		forms: map[string][]computed.BackgroundBox{
			"border-box":                     {computed.InitialBox},
			"fill-box, stroke-box, view-box": {computed.FillBox, computed.StrokeBox, computed.ViewBox},
		},
	}.check(t, computed.PropMaskOrigin)

	layerForms[computed.BackgroundBox]{
		stored: func(c *computed.Computed) []computed.BackgroundBox { return c.OwnRare().MaskClips },
		forms: map[string][]computed.BackgroundBox{
			"no-clip":                  {computed.NoClip},
			"padding-box, content-box": {computed.UnderPadding, computed.UnderContent},
		},
	}.check(t, computed.PropMaskClip)
}

func TestEveryOtherWordOfALayerIsStoredAsRead(t *testing.T) {
	t.Parallel()

	layerForms[computed.BackgroundAttachment]{
		stored: func(c *computed.Computed) []computed.BackgroundAttachment { return c.BackgroundAttachments },
		forms: map[string][]computed.BackgroundAttachment{
			"scroll":       {computed.AttachScroll},
			"FIXED, local": {computed.AttachFixed, computed.AttachLocal},
		},
	}.check(t, computed.PropBackgroundAttachment)

	layerForms[computed.BlendMode]{
		stored: func(c *computed.Computed) []computed.BlendMode { return c.BackgroundBlends },
		forms: map[string][]computed.BlendMode{
			"normal":           {computed.BlendNormal},
			"MULTIPLY, screen": {computed.BlendMultiply, computed.BlendScreen},
		},
	}.check(t, computed.PropBackgroundBlend)

	layerForms[computed.MaskMode]{
		stored: func(c *computed.Computed) []computed.MaskMode { return c.OwnRare().MaskModes },
		forms: map[string][]computed.MaskMode{
			"match-source":     {computed.MaskMatchSource},
			"alpha, LUMINANCE": {computed.MaskAlpha, computed.MaskLuminance},
		},
	}.check(t, computed.PropMaskMode)

	layerForms[computed.MaskComposite]{
		stored: func(c *computed.Computed) []computed.MaskComposite { return c.OwnRare().MaskComposites },
		forms: map[string][]computed.MaskComposite{
			"add": {computed.CompositeAdd},
			"subtract, intersect, exclude": {
				computed.CompositeSubtract,
				computed.CompositeIntersect,
				computed.CompositeExclude,
			},
		},
	}.check(t, computed.PropMaskComposite)
}

func TestALayersEndEdgeIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	read, ok := readAxisPosition(items(componentsOf("right 2em")))
	require.True(t, ok)

	assert.Equal(t, values.AxisPosition{
		Offset:  values.NewSize(computed.Fixed, values.Ems(2)),
		FromEnd: true,
	}, read)
}

func TestALayerThatIsNoneOfItsWordsReadsAsNothing(t *testing.T) {
	for name, text := range map[string]string{
		computed.PropBackgroundSize:       "",
		computed.PropBackgroundRepeat:     "repeat nope",
		computed.PropBackgroundAttachment: "fixed, nope",
		computed.PropMaskMode:             "",
	} {
		_, ok := layerLanguages()[name].read(items(componentsOf(text)))

		assert.False(t, ok, name)
	}
}
