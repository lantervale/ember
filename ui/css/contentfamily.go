//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
)

// contentProp is content: its parts in their order, flipping halfway.
func contentProp() prop {
	content := described[specifiedContent, computed.Content]{
		read:    readContent,
		resolve: (*ctx).resolveContent,
		store:   func(c *computed.Computed) *computed.Content { return &c.Content },
		how:     flips[computed.Content](),
	}

	return writtenBy(content.lateProp(), contentDeclared)
}

// resolveContent is content on the element: its attributes' text, its pictures'
// addresses, and the texts that follow one another as one.
func (x *ctx) resolveContent(s specifiedContent) computed.Content {
	content := computed.Content{Kind: s.kind}
	for _, part := range s.parts {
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
func (x *ctx) resolveContentPart(part specifiedContentPart) (computed.ContentItem, bool) {
	switch part.kind {
	case contentAttribute:
		if x.node == nil {
			return computed.ContentItem{}, false
		}
		x.perNode = true
		text, _ := x.node.Attr(part.attribute)

		return computed.ContentItem{Kind: computed.ContentString, Text: text}, true
	case contentPicture:
		address := x.sourceAddress(part.picture)

		return computed.ContentItem{Kind: computed.ContentImage, Text: address}, true
	case contentSaid:
	}

	return part.said, true
}

// countersProp is a counter property: its counters in their order, a name
// without a number counting missing, flipping halfway.
func countersProp(get func(*computed.Computed) *[]computed.Counter, missing int) prop {
	counters := described[[]specifiedCounter, []computed.Counter]{
		read:    readCounters(missing),
		resolve: (*ctx).resolveCounters,
		store:   get,
		how:     flips[[]computed.Counter](),
	}

	return writtenBy(counters.lateProp(), countersDeclared)
}

// resolveCounters is a counter property's list on the element, a math function
// rounded to the nearest integer, halves up.
func (x *ctx) resolveCounters(s []specifiedCounter) []computed.Counter {
	if len(s) == 0 {
		return nil
	}

	counters := make([]computed.Counter, len(s))
	for i, counter := range s {
		value := counter.value
		if counter.maths != nil {
			value = int(math.Floor(float64(x.resolveNumber(*counter.maths)) + 0.5))
		}
		counters[i] = computed.Counter{Name: counter.name, Value: value}
	}

	return counters
}

// computedListStyle is list-style-type as the computed style keeps it: the
// marker's kind, and the string or the counter style's name beside it.
type computedListStyle struct {
	style computed.ListStyle
	name  string
}

// listStyleTypeProp is list-style-type, needing nothing of the element.
func listStyleTypeProp() prop {
	resolve := func(_ *ctx, s computedListStyle) computedListStyle { return s }
	store := func(c *computed.Computed, s computedListStyle) {
		c.ListStyle = s.style
		c.ListName = s.name
	}
	inherit := func(dst, src *computed.Computed) {
		dst.ListStyle = src.ListStyle
		dst.ListName = src.ListName
	}

	listStyle := describedFlagged[computedListStyle, computedListStyle]{
		read:    one(readListStyleType),
		resolve: resolve,
		store:   store,
		inherit: inherit,
		anim:    anim{kind: discrete},
	}

	return writtenBy(listStyle.lateProp(), listStyleTypeDeclared)
}
