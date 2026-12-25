// Package css gives elements their text.
package css

import (
	"strings"

	"github.com/lantervale/ember/css/words"
	"github.com/lantervale/ember/ui"
)

// SetStyle styles n with sheet.
func SetStyle(n *ui.Node, sheet *Sheet) {
	n.Style = copiedBlockOf(sheet.Text)
}

// ParseLoud is Parse in capitals: it does more than pass on.
func ParseLoud(text string) *Sheet {
	return Parse(strings.ToUpper(text))
}

// copiedBlockOf is the text to copy, css.Sheet's without its spaces.
func copiedBlockOf(text string) string {
	if text == words.None {
		return ""
	}

	return strings.TrimSpace(text)
}
