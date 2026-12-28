//ember:token-free
package css

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The texts of content, the counter properties and list-style-type, from their
// values alone. Each is "" for a value it cannot say.

// contentDeclared is content as a declaration says it.
func contentDeclared(s values.Content) string {
	switch s.Kind {
	case computed.ContentNormal:
		return kwNormal
	case computed.ContentNone:
		return kwNone
	case computed.ContentItems:
	}

	written := make([]string, len(s.Parts))
	for i, part := range s.Parts {
		written[i] = contentPartDeclared(part)
		if written[i] == "" {
			return ""
		}
	}

	return strings.Join(written, " ")
}

// contentPartDeclared is one part of content.
func contentPartDeclared(part values.ContentPart) string {
	switch part.Kind {
	case values.ContentAttribute:
		return "attr(" + identDeclared(part.Attribute) + ")"
	case values.ContentPicture:
		return imageDeclared(part.Picture)
	case values.ContentSaid:
	}

	item := part.Said
	if word := firstWordOf(quoteWords, item.Kind); word != "" {
		return word
	}
	if item.Kind == computed.ContentString {
		return cssString(item.Text)
	}

	name := identDeclared(item.Name)
	opened := "counter(" + name
	if item.Kind == computed.ContentCounters {
		opened = "counters(" + name + ", " + cssString(item.Text)
	}
	if item.Style == "" {
		return opened + ")"
	}

	return opened + ", " + identDeclared(item.Style) + ")"
}

// quotesDeclared are the marks of quotes, two for each depth.
func quotesDeclared(quotes values.Quotes) string {
	switch {
	case quotes.None:
		return kwNone
	case len(quotes.Marks) == 0:
		return kwAuto
	}

	written := make([]string, len(quotes.Marks))
	for i, mark := range quotes.Marks {
		written[i] = cssString(mark)
	}

	return strings.Join(written, " ")
}

// countersDeclared are the counters of a counter property, each with its number.
func countersDeclared(counters []values.Counter) string {
	if len(counters) == 0 {
		return kwNone
	}

	written := make([]string, len(counters))
	for i, counter := range counters {
		number := strconv.Itoa(counter.Value)
		if counter.Maths != nil {
			number = numberDeclared(*counter.Maths)
		}
		if number == "" {
			return ""
		}
		written[i] = identDeclared(counter.Name) + " " + number
	}

	return strings.Join(written, " ")
}

// listStyleTypeDeclared is a marker's string, its shape's word, or its counter
// style's name.
func listStyleTypeDeclared(s values.ListStyleType) string {
	if s.Style == computed.ListString {
		return cssString(s.Name)
	}
	if s.Style == computed.ListCounter {
		return s.Name
	}

	return firstWordOf(listStyles, s.Style)
}

// firstWordOf is the word of words that stands for value, the first in the alphabet
// where several do, "" where none does.
func firstWordOf[T comparable](words map[string]T, value T) string {
	for _, word := range slices.Sorted(maps.Keys(words)) {
		if words[word] == value {
			return word
		}
	}

	return ""
}
