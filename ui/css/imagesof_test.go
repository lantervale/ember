package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// styleUnder is the computed style of an element of class item under sheet.
func styleUnder(t *testing.T, sheet *css.Sheet) *computed.Computed {
	t.Helper()
	parent := dom.NewElement(dom.Div)
	item := dom.NewElement(dom.Div)
	item.AddClass("item")
	parent.Append(item)

	cascade.Compute(parent, []*css.Sheet{sheet})

	return dom.Data(item).Style
}

// A picture given from Go styles an element as the same declaration's text
// does, on every image property: one picture, none, layers, the keywords.
func TestAPictureWrittenInGoStylesAsItsTextDoes(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	a, b := style.Picture("a.png"), style.Picture("b c.png")
	layers := style.Layers(a, style.NoImage, b)

	for _, c := range []struct {
		text        string
		declaration style.Declaration
	}{
		{`background-image: url("a.png")`, style.BackgroundImage(a)},
		{`background-image: url("a.png"), none, url("b c.png")`, style.BackgroundImage(layers)},
		{`background-image: none`, style.BackgroundImage(style.NoImage)},
		{`background-image: inherit`, style.BackgroundImage(style.Inherit)},
		{`mask-image: url("a.png"), url("b c.png")`, style.MaskImage(style.Layers(a, b))},
		{`border-image-source: url("a.png")`, style.BorderImageSource(a)},
		{`border-image-source: none`, style.BorderImageSource(style.NoImage)},
		{`mask-border-source: url("b c.png")`, style.MaskBorderSource(b)},
		{`list-style-image: url("a.png")`, style.ListStyleImage(a)},
		{`list-style-image: initial`, style.ListStyleImage(style.Initial)},
		{`background-image: none`, style.BackgroundImage(style.Layers())},
		{`background-image: url("a\a b.png")`, style.BackgroundImage(style.Picture("a\nb.png"))},
	} {
		t.Run(c.text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.Parse("item.css", ".item { "+c.text+" }")
			require.Empty(t, warns)

			typed, warns := cascade.SheetOf("item", style.Rule(item, c.declaration))
			require.Empty(t, warns)

			assert.Equal(t, styleUnder(t, written), styleUnder(t, typed))
		})
	}
}

// A late picture given from Go is settled on the element as the plain one
// styles: layers, a keyword, or unset where it is invalid.
func TestALatePictureWrittenInGoIsSettledOnTheElement(t *testing.T) {
	t.Parallel()
	item := selector.Class("item")
	layers := style.Layers(style.Picture("a.png"), style.NoImage)
	lateLayers := func(value style.Value[[]style.Image], valid bool) style.Declaration {
		return style.BackgroundImage(&style.Late[[]style.Image]{
			For: func(style.Element) (style.Value[[]style.Image], bool) { return value, valid },
		})
	}
	asLayers := style.Value[[]style.Image]{Specified: layers}
	asKeyword := style.Value[[]style.Image]{Keyword: style.Inherit}

	for name, c := range map[string]struct {
		late style.Declaration
		as   style.Declaration
	}{
		"layers":    {lateLayers(asLayers, true), style.BackgroundImage(layers)},
		"a keyword": {lateLayers(asKeyword, true), style.BackgroundImage(style.Inherit)},
		"invalid":   {lateLayers(style.Value[[]style.Image]{}, false), style.BackgroundImage(style.Unset)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			late, warns := cascade.SheetOf("late", style.Rule(item, c.late))
			require.Empty(t, warns)
			plain, warns := cascade.SheetOf("plain", style.Rule(item, c.as))
			require.Empty(t, warns)

			assert.Equal(t, styleUnder(t, plain), styleUnder(t, late))
		})
	}
}
