package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The readers of the longhands that place an element by its anchor: their
// keywords and names, with nothing of the element. A value of no component
// reads as nothing.

// readPositionArea reads position-area's value: none, or its keywords.
func readPositionArea(v []Component) (specifiedArea, bool) {
	if len(v) == 0 {
		return specifiedArea{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedArea{}, true
	}
	area, err := areaWords(v)

	return area, err == nil
}

// areaWords reads the one or two keywords of a position-area, or says why they
// make none.
func areaWords(v []Component) (specifiedArea, error) {
	words, _, err := areaKeywords(v)
	if err != nil {
		return specifiedArea{}, err
	}

	area := specifiedArea{count: len(words)}
	for i, word := range words {
		area.words[i], _ = areaWordOf(word)
	}

	return area, nil
}

// readTryFallbacks reads position-try-fallbacks' value: none, or its fallbacks
// in order.
func readTryFallbacks(v []Component) ([]specifiedTry, bool) {
	if len(v) == 0 {
		return nil, false
	}
	if isWord(v[0], kwNone) {
		return nil, true
	}
	tries, err := fallbacksOf(v)

	return tries, err == nil
}

// fallbacksOf reads the fallbacks between commas, or says which is none.
func fallbacksOf(v []Component) ([]specifiedTry, error) {
	parts := splitOn(v, func(c Component) bool { return c.Kind == Comma })

	var tries []specifiedTry
	for _, part := range parts {
		try, err := fallbackOf(part)
		if err != nil {
			return nil, err
		}
		tries = append(tries, try)
	}

	return tries, nil
}

// fallbackOf reads one fallback: an @position-try name and flips in any order,
// or a position-area.
func fallbackOf(part []Component) (specifiedTry, error) {
	if len(part) == 0 {
		return specifiedTry{}, fmt.Errorf("position-try-fallbacks has an empty fallback")
	}
	if tactics, ok := tacticsOf(part); ok {
		return tactics, nil
	}

	area, err := areaWords(part)
	if err != nil {
		return specifiedTry{}, fmt.Errorf("position-try-fallbacks: %q is no fallback", join(part))
	}

	return specifiedTry{area: area}, nil
}

// tacticsOf reads a name and flips, each at most once; false when part holds
// anything else.
func tacticsOf(part []Component) (specifiedTry, bool) {
	var try specifiedTry
	for _, c := range part {
		flip, flips := tryFlips[strings.ToLower(c.Text)]
		switch {
		case c.Kind == Ident && flips && !slices.Contains(try.flips, flip):
			try.flips = append(try.flips, flip)
		case dashed(c) && try.name == "":
			try.name = c.Text
		default:
			return specifiedTry{}, false
		}
	}

	return try, true
}

// readTryOrder reads position-try-order's keyword.
func readTryOrder(c Component) (computed.TryOrder, bool) {
	switch {
	case isWord(c, kwMostWidth, "most-inline-size"):
		return computed.TryMostWidth, true
	case isWord(c, kwMostHeight, "most-block-size"):
		return computed.TryMostHeight, true
	}

	return computed.TryNormal, true
}

// readPositionVisibility reads position-visibility's keywords, always being
// none of them.
func readPositionVisibility(v []Component) (computed.PositionVisibility, bool) {
	visibility := computed.VisibleAlways
	for _, c := range v {
		switch {
		case isWord(c, "anchor-valid"):
			visibility |= computed.AnchorValid
		case isWord(c, "anchor-visible"):
			visibility |= computed.AnchorsVisible
		case isWord(c, "no-overflow"):
			visibility |= computed.NoOverflow
		}
	}

	return visibility, len(v) > 0
}
