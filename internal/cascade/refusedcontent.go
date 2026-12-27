package cascade

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusesGenerated reports whether specified, a value of content, of a counter property
// or of quotes, is none CSS has: parts that are missing, a name that is none, or marks
// that are not in pairs.
func refusesGenerated(specified any) bool {
	switch value := specified.(type) {
	case values.Content:
		return refusedContent(value)
	case []values.Counter:
		return slices.ContainsFunc(value, func(counter values.Counter) bool {
			return counter.Name == "" || strings.EqualFold(counter.Name, computed.WordNone) || keptWord(counter.Name)
		})
	case values.Quotes:
		return len(value.Marks)%2 != 0
	default:
		return false
	}
}

func refusedContent(content values.Content) bool {
	if content.Kind != computed.ContentItems {
		return false
	}

	return len(content.Parts) == 0 || slices.ContainsFunc(content.Parts, refusedContentPart)
}

func refusedContentPart(part values.ContentPart) bool {
	switch part.Kind {
	case values.ContentAttribute:
		return part.Attribute == ""
	case values.ContentPicture:
		return part.Picture.Address == "" && len(part.Picture.Choices) == 0
	case values.ContentSaid:
	}

	item := part.Said
	if item.Kind != computed.ContentCounter && item.Kind != computed.ContentCounters {
		return false
	}

	noStyle := strings.EqualFold(item.Style, computed.WordNone)

	return item.Name == "" || noStyle || keptWord(item.Name) || keptWord(item.Style)
}

// keptWord reports whether name is a word CSS keeps for every property, which names
// nothing.
func keptWord(name string) bool {
	switch strings.ToLower(name) {
	case "initial", "inherit", "unset", "revert", "revert-layer", "default":
		return true
	default:
		return false
	}
}
