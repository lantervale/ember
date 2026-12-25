package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// resolvedOn is the style of an element that declares text.
func resolvedOn(t *testing.T, on cascade.Element, text string) *computed.Computed {
	t.Helper()
	parsed, warns := ParseInline(text, Browser())
	require.Empty(t, warns, text)

	declarations := make([]*rules.Declaration, len(parsed))
	for i := range parsed {
		declarations[i] = &parsed[i]
	}

	return cascade.Resolve(on, declarations...)
}

// inheriting is the style of a child of parent that inherits property.
func inheriting(t *testing.T, parent *computed.Computed, property string) *computed.Computed {
	t.Helper()

	return resolvedOn(t, cascade.Element{Parent: parent}, property+": inherit")
}

func TestResolveGivesTheStyleOfAPage(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"text-shadow: 1em 2px; font-size: 10px; color: red",
		"margin: 1em 2em; font: italic 20px/2 serif; border: medium solid",
		"writing-mode: vertical-rl; margin-inline-start: 3px; direction: rtl",
		"--a: 3px; width: var(--a); height: calc(2 * var(--a))",
		"color: inherit; display: unset; opacity: initial",
		"background: linear-gradient(red, blue) no-repeat; line-height: 1.5; height: 2lh",
		"transform: translateX(2rem); outline: auto; color-scheme: dark; color: CanvasText",
		"transition: width 1s; animation: a 2s; float: left; display: inline",
		"position: absolute; overflow: hidden visible; border-style: solid",
		"width: 10vw; height: 10vh; width: 20vw",
	} {
		media := Media{Width: 400, Height: 300}
		styled := el(dom.Span, "styled")
		root := page(styled)
		transitions := cascade.NewTransitions()
		transitions.SetMedia(media)
		transitions.Compute(root, []*Sheet{sheet(t, "#styled { "+text+" }")})

		want := styleOf(styled)
		got := resolvedOn(t, cascade.Element{Parent: styleOf(styled.Parent()), Media: media}, text)

		assert.Equal(t, want.Box, got.Box, text)
		assert.Equal(t, want.Flex, got.Flex, text)
		assert.Equal(t, want.Grid, got.Grid, text)
		assert.Equal(t, want.Text, got.Text, text)
		assert.Equal(t, want.Look, got.Look, text)
		assert.Equal(t, want.CurrentColor, got.CurrentColor, text)
		assert.Equal(t, want.ColorInherited, got.ColorInherited, text)
		assert.Equal(t, want.Customs, got.Customs, text)
	}
}

func TestResolveWithNoParentIsUnderARoot(t *testing.T) {
	t.Parallel()

	style := resolvedOn(t, cascade.Element{}, "color: red")
	assert.Equal(t, hex("#f00"), style.EmphasisColor, "an inherited colour that follows the element's")

	style = resolvedOn(t, cascade.Element{Root: 20}, "width: 2rem; height: 1em")
	assert.InDelta(t, 40, style.Size.Width.Px, 1e-6)
	assert.InDelta(t, 16, style.Size.Height.Px, 1e-6)
}

func TestResolveReadsTheElementsAttributes(t *testing.T) {
	t.Parallel()

	node := el(dom.Div, "wide")
	style := resolvedOn(t, cascade.Element{Node: node}, "--name: attr(id)")

	name, given := style.Customs.Get("--name")
	require.True(t, given)
	assert.Equal(t, `"wide"`, customValueText(name.Value))
}
