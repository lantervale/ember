// Package css gives elements their text.
package css

import (
	"strings"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/css/words"
)

// SetStyle styles n with sheet.
func SetStyle(n *ui.Node, sheet *css.Sheet) {
	n.Style = blockOf(sheet.Text)
}

// ParseLoud is Parse in capitals: it does more than pass on.
func ParseLoud(text string) *css.Sheet {
	return css.Parse(strings.ToUpper(text))
}

// blockOf is the text to copy, css.Sheet's without its spaces.
func blockOf(text string) string {
	if text == words.None {
		return ""
	}

	return strings.TrimSpace(text)
}
