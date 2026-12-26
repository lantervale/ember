//ember:token-free
package css

import "github.com/lantervale/ember/internal/properties"

const shortOutline = "outline"

var _ = func() bool {
	writesDeclaredShorthand(shortOutline, outlineText)

	return true
}()

// outlineText is a declared outline from its longhands, in the order Chrome writes
// them whatever the author's: the colour, the style, then the width.
func outlineText(values []string) string {
	declared := map[string]string{}
	for i, name := range properties.Shorthands[shortOutline] {
		declared[name] = values[i]
	}

	return declared["outline-color"] + " " + declared["outline-style"] + " " + declared["outline-width"]
}
