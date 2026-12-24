package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

func TestContentIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	said := func(kind computed.ContentItemKind, text string) specifiedContentPart {
		return specifiedContentPart{Said: computed.ContentItem{Kind: kind, Text: text}}
	}

	_, ok := readContent(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	normal, ok := readContent(namesValue(t, "content: normal"))
	assert.True(t, ok)
	assert.Equal(t, specifiedContent{}, normal)
	none, _ := readContent(namesValue(t, "content: none"))
	assert.Equal(t, specifiedContent{Kind: computed.ContentNone}, none)

	content, ok := readContent(namesValue(t, `content: "a" attr(DATA-X) open-quote counters(c, ".") / "alt"`))
	assert.True(t, ok)
	assert.Equal(t, computed.ContentItems, content.Kind)
	assert.Equal(t, []specifiedContentPart{
		said(computed.ContentString, "a"),
		{Kind: contentAttribute, Attribute: "data-x"},
		said(computed.ContentOpenQuote, ""),
		{Said: computed.ContentItem{Kind: computed.ContentCounters, Name: "c", Text: "."}},
	}, content.Parts, "the text after the / is left out")
}

func TestContentAsksTheElementItsAttributeAlone(t *testing.T) {
	t.Parallel()
	node := dom.NewElement(dom.Div)
	node.SetAttr("data-x", "seen")
	plain, _ := readContent(namesValue(t, `content: "a" "b"`))
	asking, _ := readContent(namesValue(t, `content: "a" attr(data-x) "b"`))

	x := &ctx{c: computed.Blank(), node: node}
	assert.Equal(t, computed.Content{
		Kind:  computed.ContentItems,
		Items: []computed.ContentItem{{Kind: computed.ContentString, Text: "ab"}},
	}, x.resolveContent(plain), "texts that follow one another are one")
	assert.False(t, x.perNode, "a style that asks nothing is shared")

	assert.Equal(t, computed.Content{
		Kind:  computed.ContentItems,
		Items: []computed.ContentItem{{Kind: computed.ContentString, Text: "aseenb"}},
	}, x.resolveContent(asking))
	assert.True(t, x.perNode, "the attribute is the element's own")
}

func TestACounterCountsWhatItsPropertyAddsUntilItIsGivenANumber(t *testing.T) {
	t.Parallel()
	value := namesValue(t, "counter-increment: c d -2 e calc(1em / 2px)")

	counters, ok := readCounters(1)(value)

	assert.True(t, ok)
	require.Len(t, counters, 3)
	assert.Equal(t, specifiedCounter{Name: "c", Value: 1}, counters[0])
	assert.Equal(t, specifiedCounter{Name: "d", Value: -2}, counters[1])
	assert.NotNil(t, counters[2].Maths, "a math function waits for the element")

	x := &ctx{c: computed.Blank(), em: 5}
	assert.Equal(t, []computed.Counter{
		{Name: "c", Value: 1},
		{Name: "d", Value: -2},
		{Name: "e", Value: 3},
	}, x.resolveCounters(counters), "rounded to the nearest integer, halves up")

	none, ok := readCounters(1)(namesValue(t, "counter-increment: none"))
	assert.True(t, ok)
	assert.Nil(t, x.resolveCounters(none))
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

// What the table's entries read at parse and place on the element is what their
// set gives, and a child inherits it whole.
func TestAContentValuePlacedIsTheValueSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"content": {
			"normal", "none", `"a" attr(data-x) url(a.png) close-quote`, "counter(c, upper-roman)",
			"cross-fade(url(a.png), currentcolor)",
		},
		"counter-reset":     {"none", "c", "c 3 d", "c calc(1em / 2px)"},
		"counter-increment": {"none", "c", "c 3 d"},
		"counter-set":       {"none", "c", "c 3 d"},
		"list-style-type":   {"none", "square", "decimal", `"- "`, `symbols("*" "+")`},
	}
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
	node := dom.NewElement(dom.Div)
	node.SetAttr("data-x", "seen")

	for name, values := range forms {
		p := bothHalves[name]
		require.NotNil(t, p.read, "%s is read once, at parse", name)
		assert.Equal(t, discrete, p.anim.kind, name)
		for _, value := range values {
			written := namesValue(t, name+": "+value)
			set := &ctx{c: computed.Blank(), node: node, em: 10}
			p.readAndPlace(set, written)

			specified, ok := p.read(written)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank(), node: node, em: 10}
			p.place(placed, specified)
			child := computed.Blank()
			p.inherit(child, placed.c)

			assert.Equal(t, keptOf(set.c), keptOf(placed.c), "%s: %s", name, value)
			assert.Equal(t, keptOf(placed.c), keptOf(child), "%s: %s", name, value)
		}
	}
}
