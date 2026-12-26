package style

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// FontFamilyValue is what FontFamily is given: the name of a family, several, the
// first there is being used, a keyword of the cascade, or a late value.
type FontFamilyValue interface {
	string | []string | Keyword | *Late[[]string]
}

// FontFamily is the family of an element's text, which what it holds inherits. The
// generic families go by their CSS names: "monospace", "sans-serif", "system-ui".
//
//go:noinline
func FontFamily[V FontFamilyValue](value V) Declaration {
	return declareFamilies(value)
}

//go:noinline
func declareFamilies(value any) Declaration {
	if one, alone := value.(string); alone {
		value = []string{one}
	}

	return declare[[]string]("font-family", value)
}

// FontValue is what Font is given: a keyword of the cascade, today.
type FontValue interface {
	Keyword
}

// Font is the font shorthand given a keyword of the cascade: every longhand it
// stands for, those of the size, the family, the weight, the style, the stretch,
// the line's height and the variants and features a system font sets, each given
// that keyword, as CSS's font does. It gives font-size-adjust and
// font-variation-settings the keyword too, as Chrome's font does, though ember's
// font in a text leaves them.
//
//go:noinline
func Font[V FontValue](value V) Group {
	longhands := append(slices.Clone(properties.Longhands("font")), fontAlsoSets...)
	group := make(Group, len(longhands))
	for i, name := range longhands {
		group[i] = declare[any](name, value)
	}

	return group
}

// fontAlsoSets are the longhands Chrome's font sets that ember's font shorthand
// does not.
//
//nolint:gochecknoglobals // a fixed list
var fontAlsoSets = []string{computed.PropFontSizeAdjust, computed.PropFontVariations}
