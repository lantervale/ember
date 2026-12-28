package style

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// ContentKind is what Content takes: what a pseudo-element holds. It is made by name:
// ContentOf, NoContent.
type ContentKind = values.Content

// NoContent is nothing: the pseudo-element has no box.
//
//nolint:gochecknoglobals // a constant of a struct type
var NoContent = ContentKind{Kind: computed.ContentNone}

// ContentPart is one part of what ContentOf holds: Text, AttributeText, CounterText,
// CountersText, ContentPicture, OpenQuote or CloseQuote.
type ContentPart = values.ContentPart

// The marks of a quote, by the Quotes of the element and by how deep it stands in others.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	OpenQuote  = ContentPart{Said: computed.ContentItem{Kind: computed.ContentOpenQuote}}
	CloseQuote = ContentPart{Said: computed.ContentItem{Kind: computed.ContentCloseQuote}}
)

// ContentOf is parts, one after the other. With no part, Content refuses it: a box with
// nothing in it holds Text("").
//
//	style.Content(style.ContentOf(
//		style.CounterText("chapter", style.ListUpperRoman),
//		style.Text(". "),
//	))
func ContentOf(parts ...ContentPart) ContentKind {
	return ContentKind{
		Kind:  computed.ContentItems,
		Parts: slices.Clone(parts),
	}
}

// Text is the text said.
func Text(said string) ContentPart {
	item := computed.ContentItem{
		Kind: computed.ContentString,
		Text: said,
	}

	return ContentPart{Said: item}
}

// AttributeText is the text of the element's attribute of that name, none where it has
// not the attribute.
func AttributeText(name string) ContentPart {
	return ContentPart{
		Kind:      values.ContentAttribute,
		Attribute: strings.ToLower(name),
	}
}

// CounterText is the number of the counter of that name, as list writes one.
func CounterText(name string, list ListStyle) ContentPart {
	item := computed.ContentItem{
		Kind:  computed.ContentCounter,
		Name:  name,
		Style: counterStyleOf(list),
	}

	return ContentPart{Said: item}
}

// CountersText is the numbers of every counter of that name the element stands in, the
// outermost first, between two of them the text between: 2.1.3 in a list of lists.
func CountersText(name, between string, list ListStyle) ContentPart {
	item := computed.ContentItem{
		Kind:  computed.ContentCounters,
		Name:  name,
		Text:  between,
		Style: counterStyleOf(list),
	}

	return ContentPart{Said: item}
}

// ContentPicture is a picture by its address, as Picture's.
func ContentPicture(address string) ContentPart {
	return ContentPart{
		Kind:    values.ContentPicture,
		Picture: Picture(address),
	}
}

// counterStyleOf is the name of the counter style list writes with, "" for the plain
// number.
func counterStyleOf(list ListStyle) string {
	switch list.Style {
	case computed.ListDisc:
		return "disc"
	case computed.ListCircle:
		return "circle"
	case computed.ListSquare:
		return "square"
	case computed.ListDisclosureClosed:
		return "disclosure-closed"
	case computed.ListDisclosureOpen:
		return "disclosure-open"
	case computed.ListCounter, computed.ListString:
		if list == ListDecimal {
			return ""
		}

		return list.Name
	case computed.ListNone:
	}

	return computed.WordNone
}

// ContentValue is what Content is given: a ContentKind, a keyword of the cascade, or a
// late value.
type ContentValue interface {
	ContentKind | Keyword | *Late[ContentKind]
}

// Content is what a pseudo-element holds: a rule of Before or After has no box without it.
func Content[V ContentValue](value V) Declaration {
	return declare[ContentKind]("content", value)
}

// Counter is a counter and its number, for CounterReset, CounterIncrement and CounterSet.
// It is made by name: Count.
type Counter = values.Counter

// Count is the counter of that name, and the number it starts from, is set to, or moves
// by.
func Count(name string, number int) Counter {
	return Counter{
		Name:  name,
		Value: number,
	}
}

// CounterReset starts each counter from its number, for the element, what it holds and
// what follows it. With none it starts no counter.
func CounterReset(counters ...Counter) Declaration {
	return declareCounters("counter-reset", counters)
}

// CounterIncrement moves each counter by its number, below 0 downwards. With none it
// moves no counter.
func CounterIncrement(counters ...Counter) Declaration {
	return declareCounters("counter-increment", counters)
}

// CounterSet sets each counter to its number, and starts none. With none it sets no
// counter.
func CounterSet(counters ...Counter) Declaration {
	return declareCounters("counter-set", counters)
}

func declareCounters(property string, counters []Counter) Declaration {
	if len(counters) == 0 {
		return declare[[]Counter](property, []Counter(nil))
	}

	return declare[[]Counter](property, slices.Clone(counters))
}

// Quotes are the marks OpenQuote and CloseQuote draw, which what the element holds
// inherits: two for a quote, then two for a quote in it, and so on. With none they draw
// nothing, and an odd number is refused.
func Quotes(marks ...string) Declaration {
	quotes := values.Quotes{
		Marks: slices.Clone(marks),
		None:  len(marks) == 0,
	}

	return declare[values.Quotes]("quotes", quotes)
}
