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
// values alone. Each is "" for a value it cannot say: a picture's text is the
// images' own.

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
		return "attr(" + part.Attribute + ")"
	case values.ContentPicture:
		return ""
	case values.ContentSaid:
	}

	item := part.Said
	if word := firstWordOf(quoteWords, item.Kind); word != "" {
		return word
	}
	if item.Kind == computed.ContentString {
		return cssString(item.Text)
	}

	opened := "counter(" + item.Name
	if item.Kind == computed.ContentCounters {
		opened = "counters(" + item.Name + ", " + cssString(item.Text)
	}
	if item.Style == "" {
		return opened + ")"
	}

	return opened + ", " + item.Style + ")"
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
		written[i] = counter.Name + " " + number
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
