package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The readers of the longhands that place an element by its anchor: their
// keywords and names, with nothing of the element. A value of no component
// reads as nothing.

// readPositionArea reads position-area's value: none, or its keywords.
func readPositionArea(v []Component) (values.Area, bool) {
	if len(v) == 0 {
		return values.Area{}, false
	}
	if isWord(v[0], kwNone) {
		return values.Area{}, true
	}
	area, err := areaWords(v)

	return area, err == nil
}

// areaWords reads the one or two keywords of a position-area, or says why they
// make none.
func areaWords(v []Component) (values.Area, error) {
	words, _, err := areaKeywords(v)
	if err != nil {
		return values.Area{}, err
	}

	area := values.Area{Count: len(words)}
	for i, word := range words {
		area.Words[i], _ = areaWordOf(word)
	}

	return area, nil
}

// readTryFallbacks reads position-try-fallbacks' value: none, or its fallbacks
// in order.
func readTryFallbacks(v []Component) ([]values.Try, bool) {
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
func fallbacksOf(v []Component) ([]values.Try, error) {
	parts := splitOn(v, func(c Component) bool { return c.Kind == Comma })

	var tries []values.Try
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
func fallbackOf(part []Component) (values.Try, error) {
	if len(part) == 0 {
		return values.Try{}, fmt.Errorf("position-try-fallbacks has an empty fallback")
	}
	if tactics, ok := tacticsOf(part); ok {
		return tactics, nil
	}

	area, err := areaWords(part)
	if err != nil {
		return values.Try{}, fmt.Errorf("position-try-fallbacks: %q is no fallback", join(part))
	}

	return values.Try{Area: area}, nil
}

// tacticsOf reads a name and flips, each at most once; false when part holds
// anything else.
func tacticsOf(part []Component) (values.Try, bool) {
	var try values.Try
	for _, c := range part {
		flip, flips := tryFlips[strings.ToLower(c.Text)]
		switch {
		case c.Kind == Ident && flips && !slices.Contains(try.Flips, flip):
			try.Flips = append(try.Flips, flip)
		case dashed(c) && try.Name == "":
			try.Name = c.Text
		default:
			return values.Try{}, false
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
