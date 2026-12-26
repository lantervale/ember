package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestContentIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	said := func(kind computed.ContentItemKind, text string) values.ContentPart {
		return values.ContentPart{Said: computed.ContentItem{Kind: kind, Text: text}}
	}

	_, ok := readContent(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	normal, ok := readContent(namesValue(t, "content: normal"))
	assert.True(t, ok)
	assert.Equal(t, values.Content{}, normal)
	none, _ := readContent(namesValue(t, "content: none"))
	assert.Equal(t, values.Content{Kind: computed.ContentNone}, none)

	content, ok := readContent(namesValue(t, `content: "a" attr(DATA-X) open-quote counters(c, ".") / "alt"`))
	assert.True(t, ok)
	assert.Equal(t, computed.ContentItems, content.Kind)
	assert.Equal(t, []values.ContentPart{
		said(computed.ContentString, "a"),
		{Kind: values.ContentAttribute, Attribute: "data-x"},
		said(computed.ContentOpenQuote, ""),
		{Said: computed.ContentItem{Kind: computed.ContentCounters, Name: "c", Text: "."}},
	}, content.Parts, "the text after the / is left out")
}

func TestContentShowsTheElementsAttribute(t *testing.T) {
	t.Parallel()
	node := dom.NewElement(dom.Div)
	node.SetAttr("data-x", "seen")

	shown := resolvedOn(t, cascade.Element{Node: node}, `content: "a" "b"`)
	assert.Equal(t, computed.Content{
		Kind:  computed.ContentItems,
		Items: []computed.ContentItem{{Kind: computed.ContentString, Text: "ab"}},
	}, shown.Content, "texts that follow one another are one")

	asking := resolvedOn(t, cascade.Element{Node: node}, `content: "a" attr(data-x) "b"`)
	assert.Equal(t, computed.Content{
		Kind:  computed.ContentItems,
		Items: []computed.ContentItem{{Kind: computed.ContentString, Text: "aseenb"}},
	}, asking.Content)
}

func TestACounterCountsWhatItsPropertyAddsUntilItIsGivenANumber(t *testing.T) {
	t.Parallel()
	value := namesValue(t, "counter-increment: c d -2 e calc(1em / 2px)")

	counters, ok := readCounters(1)(value)

	assert.True(t, ok)
	require.Len(t, counters, 3)
	assert.Equal(t, values.Counter{Name: "c", Value: 1}, counters[0])
	assert.Equal(t, values.Counter{Name: "d", Value: -2}, counters[1])
	assert.NotNil(t, counters[2].Maths, "a math function waits for the element")

	style := resolvedOn(t, cascade.Element{}, "font-size: 5px; counter-increment: c d -2 e calc(1em / 2px)")
	assert.Equal(t, []computed.Counter{
		{Name: "c", Value: 1},
		{Name: "d", Value: -2},
		{Name: "e", Value: 3},
	}, style.CounterIncrement, "rounded to the nearest integer, halves up")

	assert.Nil(t, resolvedOn(t, cascade.Element{}, "counter-increment: none").CounterIncrement)
}

func TestAListStyleIsAShapeAStringOrACounterStyle(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]values.ListStyleType{
		"DISC":        {Style: computed.ListDisc},
		"none":        {Style: computed.ListNone},
		`"disc"`:      {Style: computed.ListString, Name: "disc"},
		"Lower-Roman": {Style: computed.ListCounter, Name: "lower-roman"},
		"My-Style":    {Style: computed.ListCounter, Name: "My-Style"},
	} {
		got, ok := readListStyleType(namesValue(t, "list-style-type: "+text)[0])
		assert.True(t, ok, text)
		assert.Equal(t, want, got, text)
	}
}

func TestTheContentLonghandsAreStoredAndInheritedWhole(t *testing.T) {
	t.Parallel()
	type kept struct {
		content               computed.Content
		reset, increment, set []computed.Counter
		list                  values.ListStyleType
	}
	keptOf := func(c *computed.Computed) kept {
		return kept{
			content:   c.Content,
			reset:     c.CounterReset,
			increment: c.CounterIncrement,
			set:       c.CounterSet,
			list:      values.ListStyleType{Style: c.ListStyle, Name: c.ListName},
		}
	}
	shown := func(items ...computed.ContentItem) kept {
		return kept{content: computed.Content{Kind: computed.ContentItems, Items: items}}
	}

	for property, forms := range map[string]map[string]kept{
		"content": {
			"normal": {},
			"none":   {content: computed.Content{Kind: computed.ContentNone}},
			`"a" url(a.png) close-quote`: shown(
				computed.ContentItem{Kind: computed.ContentString, Text: "a"},
				computed.ContentItem{Kind: computed.ContentImage, Text: "a.png"},
				computed.ContentItem{Kind: computed.ContentCloseQuote},
			),
			"counter(c, upper-roman)": shown(
				computed.ContentItem{Kind: computed.ContentCounter, Name: "c", Style: "upper-roman"},
			),
		},
		"counter-reset": {
			"none":  {},
			"c 3 d": {reset: []computed.Counter{{Name: "c", Value: 3}, {Name: "d"}}},
		},
		"counter-increment": {
			"none":  {},
			"c 3 d": {increment: []computed.Counter{{Name: "c", Value: 3}, {Name: "d", Value: 1}}},
		},
		"counter-set": {
			"none":  {},
			"c 3 d": {set: []computed.Counter{{Name: "c", Value: 3}, {Name: "d"}}},
		},
		"list-style-type": {
			"none":    {list: values.ListStyleType{Style: computed.ListNone}},
			"square":  {list: values.ListStyleType{Style: computed.ListSquare}},
			"decimal": {list: values.ListStyleType{Style: computed.ListCounter, Name: "decimal"}},
			`"- "`:    {list: values.ListStyleType{Style: computed.ListString, Name: "- "}},
		},
	} {
		require.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)
		for value, want := range forms {
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, keptOf(style), "%s: %s", property, value)
			assert.Equal(t, want, keptOf(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}
