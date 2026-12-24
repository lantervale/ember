package css

import (
	"strings"
)

// The readers of the border sides (bordersides.go).

// readBorderStyle reads a border-*-style: the style its word names, false for
// a word that is none.
func readBorderStyle(c Component) (specifiedBorderStyle, bool) {
	style, ok := borderStyles[strings.ToLower(c.Text)]

	return specifiedBorderStyle{Style: style, Hidden: isWord(c, kwHidden)}, ok
}
