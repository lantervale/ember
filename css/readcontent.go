package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The readers of content, the counter properties and list-style-type: their
// checked value with nothing of the element. A value of no component reads as
// nothing.

// readContent reads content's value.
func readContent(v []Component) (values.Content, bool) {
	switch {
	case len(v) == 0:
		return values.Content{}, false
	case len(v) == 1 && isWord(v[0], kwNormal):
		return values.Content{}, true
	case len(v) == 1 && isWord(v[0], kwNone):
		return values.Content{Kind: computed.ContentNone}, true
	}

	content := values.Content{Kind: computed.ContentItems}
	for _, c := range v {
		if isSlash(c) {
			break
		}
		content.Parts = append(content.Parts, readContentPart(c))
	}

	return content, true
}

// readContentPart reads one part of content.
func readContentPart(c Component) values.ContentPart {
	said := func(item computed.ContentItem) values.ContentPart {
		return values.ContentPart{Said: item}
	}

	switch {
	case c.Kind == String:
		return said(computed.ContentItem{Kind: computed.ContentString, Text: c.Text})
	case c.Kind == Ident:
		return said(computed.ContentItem{Kind: quoteWords[strings.ToLower(c.Text)]})
	case c.Kind == URL || strings.EqualFold(c.Text, "url") || isCrossFade(c) || isImageSet(c):
		picture, _ := readSourceAsWritten([]Component{c})
		return values.ContentPart{Kind: values.ContentPicture, Picture: picture}
	case strings.EqualFold(c.Text, "attr"):
		name := items(c.Args)[0].Text
		return values.ContentPart{Kind: values.ContentAttribute, Attribute: strings.ToLower(name)}
	default:
		return said(readContentCounter(c))
	}
}

// readContentCounter reads counter() or counters().
func readContentCounter(c Component) computed.ContentItem {
	arguments := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	item := computed.ContentItem{
		Kind: computed.ContentCounter,
		Name: arguments[0][0].Text,
	}

	styleAt := 1
	if strings.EqualFold(c.Text, "counters") {
		item.Kind = computed.ContentCounters
		item.Text = arguments[1][0].Text
		styleAt = 2
	}
	if len(arguments) > styleAt {
		item.Style = counterStyleRef(arguments[styleAt][0])
	}

	return item
}

// readCounters reads a counter property's list, whose names without a number
// have missing; none is an empty list.
func readCounters(missing int) func(v []Component) ([]values.Counter, bool) {
	return func(v []Component) ([]values.Counter, bool) {
		if len(v) == 0 {
			return nil, false
		}
		if len(v) == 1 && isWord(v[0], kwNone) {
			return nil, true
		}

		var counters []values.Counter
		for _, c := range v {
			if c.Kind == Ident {
				counters = append(counters, values.Counter{Name: c.Text, Value: missing})
				continue
			}
			if len(counters) > 0 {
				readCounterValue(c, &counters[len(counters)-1])
			}
		}

		return counters, true
	}
}

// readCounterValue reads the number c into counter.
func readCounterValue(c Component, counter *values.Counter) {
	if c.Kind == Number {
		counter.Value = int(c.Num)
		return
	}

	maths, _ := readNumber(c)
	counter.Maths = &maths
}

// readListStyleType reads list-style-type's value: a string, a shape ui draws
// itself, or a counter style by its name.
func readListStyleType(c Component) (values.ListStyleType, bool) {
	if c.Kind == String {
		return values.ListStyleType{Style: computed.ListString, Name: c.Text}, true
	}

	shape, isShape := listStyles[strings.ToLower(c.Text)]
	if isShape && c.Kind == Ident {
		return values.ListStyleType{Style: shape}, true
	}

	return values.ListStyleType{Style: computed.ListCounter, Name: counterStyleRef(c)}, true
}
