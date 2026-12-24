//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// describedContent is content: its parts in their order, flipping halfway.
func describedContent() described[values.Content, computed.Content] {
	return described[values.Content, computed.Content]{
		resolve: (*ctx).resolveContent,
		store:   func(c *computed.Computed) *computed.Content { return &c.Content },
		how:     flips[computed.Content](),
	}
}

// resolveContent is content on the element: its attributes' text, its pictures'
// addresses, and the texts that follow one another as one.
func (x *ctx) resolveContent(s values.Content) computed.Content {
	content := computed.Content{Kind: s.Kind}
	for _, part := range s.Parts {
		item, shown := x.resolveContentPart(part)
		if !shown {
			continue
		}

		last := len(content.Items) - 1
		if item.Kind == computed.ContentString && last >= 0 && content.Items[last].Kind == computed.ContentString {
			content.Items[last].Text += item.Text
			continue
		}
		content.Items = append(content.Items, item)
	}

	return content
}

// resolveContentPart is a part of content on the element, false for an
// attribute where there is no element to ask.
func (x *ctx) resolveContentPart(part values.ContentPart) (computed.ContentItem, bool) {
	switch part.Kind {
	case values.ContentAttribute:
		if x.node == nil {
			return computed.ContentItem{}, false
		}
		x.perNode = true
		text, _ := attributeNamed(x.node, part.Attribute)

		return computed.ContentItem{Kind: computed.ContentString, Text: text}, true
	case values.ContentPicture:
		address := x.sourceAddress(part.Picture)

		return computed.ContentItem{Kind: computed.ContentImage, Text: address}, true
	case values.ContentSaid:
	}

	return part.Said, true
}

// describedCounters is a counter property: its counters in their order,
// flipping halfway.
func describedCounters(
	get func(*computed.Computed) *[]computed.Counter,
) described[[]values.Counter, []computed.Counter] {
	return described[[]values.Counter, []computed.Counter]{
		resolve: (*ctx).resolveCounters,
		store:   get,
		how:     flips[[]computed.Counter](),
	}
}

// resolveCounters is a counter property's list on the element, a math function
// rounded to the nearest integer, halves up.
func (x *ctx) resolveCounters(s []values.Counter) []computed.Counter {
	if len(s) == 0 {
		return nil
	}

	counters := make([]computed.Counter, len(s))
	for i, counter := range s {
		value := counter.Value
		if counter.Maths != nil {
			value = int(math.Floor(float64(x.resolveNumber(*counter.Maths)) + 0.5))
		}
		counters[i] = computed.Counter{Name: counter.Name, Value: value}
	}

	return counters
}

// describedListStyleType is list-style-type, needing nothing of the element.
func describedListStyleType() describedFlagged[values.ListStyleType, values.ListStyleType] {
	resolve := func(_ *ctx, s values.ListStyleType) values.ListStyleType { return s }
	store := func(c *computed.Computed, s values.ListStyleType) {
		c.ListStyle = s.Style
		c.ListName = s.Name
	}
	inherit := func(dst, src *computed.Computed) {
		dst.ListStyle = src.ListStyle
		dst.ListName = src.ListName
	}

	return describedFlagged[values.ListStyleType, values.ListStyleType]{
		resolve: resolve,
		store:   store,
		inherit: inherit,
		anim:    anim{kind: discrete},
	}
}

func contentProps() map[string]engineProp {
	//nolint:goconst // the content properties' table
	return map[string]engineProp{
		"content": describedContent().engine(),
		"counter-reset": describedCounters(
			func(c *computed.Computed) *[]computed.Counter { return &c.CounterReset },
		).engine(),
		"counter-increment": describedCounters(
			func(c *computed.Computed) *[]computed.Counter { return &c.CounterIncrement },
		).engine(),
		"counter-set": describedCounters(
			func(c *computed.Computed) *[]computed.Counter { return &c.CounterSet },
		).engine(),
		"quotes": describedQuotes().engine(),
	}
}
