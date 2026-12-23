package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The readers of content, the counter properties and list-style-type: their
// checked value with nothing of the element. A value of no component reads as
// nothing.

// contentKind is what a part of content is before the element is known.
type contentKind uint8

const (
	// contentSaid is a part that is its own computed one: a string, a quote,
	// a counter.
	contentSaid contentKind = iota
	// contentAttribute is attr(), the text of the element's attribute.
	contentAttribute
	// contentPicture is an image, its address joined to its sheet's.
	contentPicture
)

// specifiedContentPart is one part of content as declared.
type specifiedContentPart struct {
	kind      contentKind
	said      computed.ContentItem
	attribute string
	picture   specifiedImage
}

// specifiedContent is content as declared: normal, none, or its parts in their
// order. The text after a / stands for them where they can't be shown, and is
// left out.
type specifiedContent struct {
	kind  computed.ContentKind
	parts []specifiedContentPart
}

// readContent reads content's value.
func readContent(v []Component) (specifiedContent, bool) {
	switch {
	case len(v) == 0:
		return specifiedContent{}, false
	case len(v) == 1 && isWord(v[0], kwNormal):
		return specifiedContent{}, true
	case len(v) == 1 && isWord(v[0], kwNone):
		return specifiedContent{kind: computed.ContentNone}, true
	}

	content := specifiedContent{kind: computed.ContentItems}
	for _, c := range v {
		if isSlash(c) {
			break
		}
		content.parts = append(content.parts, readContentPart(c))
	}

	return content, true
}

// readContentPart reads one part of content.
func readContentPart(c Component) specifiedContentPart {
	said := func(item computed.ContentItem) specifiedContentPart {
		return specifiedContentPart{said: item}
	}

	switch {
	case c.Kind == String:
		return said(computed.ContentItem{Kind: computed.ContentString, Text: c.Text})
	case c.Kind == Ident:
		return said(computed.ContentItem{Kind: quoteWords[strings.ToLower(c.Text)]})
	case c.Kind == URL || strings.EqualFold(c.Text, "url") || isCrossFade(c):
		picture, _ := readSourceAsWritten([]Component{c})
		return specifiedContentPart{kind: contentPicture, picture: picture}
	case strings.EqualFold(c.Text, "attr"):
		name := items(c.Args)[0].Text
		return specifiedContentPart{kind: contentAttribute, attribute: strings.ToLower(name)}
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

// specifiedCounter is one counter of a counter property as declared: its name
// and its number, or the math function its number is.
type specifiedCounter struct {
	name  string
	value int
	maths *Dim
}

// readCounters reads a counter property's list, whose names without a number
// have missing; none is an empty list.
func readCounters(missing int) func(v []Component) ([]specifiedCounter, bool) {
	return func(v []Component) ([]specifiedCounter, bool) {
		if len(v) == 0 {
			return nil, false
		}
		if len(v) == 1 && isWord(v[0], kwNone) {
			return nil, true
		}

		var counters []specifiedCounter
		for _, c := range v {
			if c.Kind == Ident {
				counters = append(counters, specifiedCounter{name: c.Text, value: missing})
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
func readCounterValue(c Component, counter *specifiedCounter) {
	if c.Kind == Number {
		counter.value = int(c.Num)
		return
	}

	maths, _ := readNumber(c)
	counter.maths = &maths
}

// readListStyleType reads list-style-type's value: a string, a shape ui draws
// itself, or a counter style by its name.
func readListStyleType(c Component) (computedListStyle, bool) {
	if c.Kind == String {
		return computedListStyle{style: computed.ListString, name: c.Text}, true
	}

	shape, isShape := listStyles[strings.ToLower(c.Text)]
	if isShape && c.Kind == Ident {
		return computedListStyle{style: shape}, true
	}

	return computedListStyle{style: computed.ListCounter, name: counterStyleRef(c)}, true
}
