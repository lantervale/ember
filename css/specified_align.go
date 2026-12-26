package css

import (
	"strings"

	"github.com/lantervale/ember/internal/properties"
)

// The specified forms of the alignment properties, as Chrome serializes
// them: first baseline as baseline, legacy before its side, and a
// place-… shorthand's two halves as one when they are the same.

var _ = func() bool {
	for short, long := range properties.Shorthands {
		if !strings.HasPrefix(short, "place-") {
			continue
		}
		specifiedForm(short, placeSpecified(short))
		for _, name := range long {
			specifiedForm(name, alignSpecified)
		}
	}
	return true
}()

// alignSpecified is an alignment longhand's value, its words in lower
// case, first baseline as baseline and legacy before its side.
func alignSpecified(v []Component) string {
	words := items(v)
	if side := legacySide(words); side != "" {
		return kwLegacy + " " + side
	}
	text := strings.ToLower(spelled(words))
	if text == "first "+kwBaseline {
		return kwBaseline
	}
	return text
}

// placeSpecified is the specified form of the place-… shorthand short:
// its two longhands', one when they are the same.
func placeSpecified(short string) func(v []Component) string {
	return func(v []Component) string {
		long, err := expand(short, items(v))
		if err != nil {
			return spelled(items(v))
		}
		names := properties.Shorthands[short]
		align := alignSpecified(long[names[0]])
		justify := alignSpecified(long[names[1]])
		return pairText([]string{align, justify})
	}
}
