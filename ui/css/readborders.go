package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/values"
)

// The readers of the border sides (bordersides.go).

// readBorderStyle reads a border-*-style: the style its word names, false for
// a word that is none.
func readBorderStyle(c Component) (values.BorderStyle, bool) {
	style, ok := borderStyles[strings.ToLower(c.Text)]

	return values.BorderStyle{Style: style, Hidden: isWord(c, kwHidden)}, ok
}
