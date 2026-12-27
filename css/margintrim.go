package css

import (
	"errors"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var _ = func() bool {
	specifiedForm("margin-trim", func(v []Component) string {
		return marginTrimDeclared(readMarginTrim(v))
	})

	_ = writes("margin-trim", marginTrimText, always)

	return true
}()

func marginTrimText(s *computed.Computed) string { return marginTrimDeclared(s.MarginTrim) }

// blockEdge is a block's edge as margin-trim names it.
//
//nolint:gochecknoglobals // lookup table
var blockEdge = map[string]computed.MarginTrim{
	kwBlock:       computed.TrimMarginBlock,
	"block-start": computed.TrimMarginStart,
	"block-end":   computed.TrimMarginEnd,
}

// checkMarginTrim takes none, block, or block-start and block-end, one or both in
// either order. The inline edges are refused, as in Chrome.
func checkMarginTrim(v []Component) error {
	switch {
	case len(v) == 1 && isWord(v[0], kwNone, kwBlock, "block-start", "block-end"):
		return nil
	case len(v) == 2 && isWord(v[0], "block-start") && isWord(v[1], "block-end"):
		return nil
	case len(v) == 2 && isWord(v[0], "block-end") && isWord(v[1], "block-start"):
		return nil
	}

	return errors.New("expected none, block, or block-start and block-end")
}

// readMarginTrim reads margin-trim's checked value as the edges it names.
func readMarginTrim(v []Component) computed.MarginTrim {
	var edges computed.MarginTrim
	for _, word := range v {
		edges |= blockEdge[strings.ToLower(word.Text)]
	}

	return edges
}

// marginTrimDeclared is the edges in CSS, in the fewest words.
func marginTrimDeclared(edges computed.MarginTrim) string {
	for word, named := range blockEdge {
		if named == edges {
			return word
		}
	}

	return kwNone
}
