package agent

import (
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// numberings are the types of a numbered list, whose case counts.
//
//nolint:gochecknoglobals // lookup table
var numberings = map[string]style.ListStyle{
	"1": style.ListDecimal,
	"a": style.ListLowerAlpha,
	"A": style.ListUpperAlpha,
	"i": style.ListLowerRoman,
	"I": style.ListUpperRoman,
}

// bullets are the types of a list of bullets, in lower case.
//
//nolint:gochecknoglobals // lookup table
var bullets = map[string]style.ListStyle{
	"disc":   style.ListDisc,
	"circle": style.ListCircle,
	"square": style.ListSquare,
	noneWord: style.ListNone,
}

// numberingOf is the type of a numbered list.
func numberingOf(value string) []rules.Declaration {
	marker, known := numberings[value]
	if !known {
		return nil
	}

	return []rules.Declaration{style.ListStyleType(marker)}
}

// bulletOf is the type of a list of bullets.
func bulletOf(value string) []rules.Declaration {
	marker, known := bullets[strings.ToLower(value)]
	if !known {
		return nil
	}

	return []rules.Declaration{style.ListStyleType(marker)}
}

// markerOf is the type of a list item, which either list may hold.
func markerOf(value string) []rules.Declaration {
	numbered := numberingOf(value)
	if numbered != nil {
		return numbered
	}

	return bulletOf(value)
}
