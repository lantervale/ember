package fonts

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// serifNames are the families of macOS it falls back to serif faces beside, in lower case:
// Chrome 158's answers on macOS 26, asked family by family, since the fonts do not say it
// themselves.
//
//nolint:gochecknoglobals // a table
var serifNames = map[string]bool{
	"american typewriter":  true,
	"apple chancery":       true,
	"athelas":              true,
	"baskerville":          true,
	"big caslon":           true,
	"bodoni 72":            true,
	"bodoni 72 oldstyle":   true,
	"bodoni 72 smallcaps":  true,
	"bradley hand":         true,
	"brush script mt":      true,
	"chalkboard":           true,
	"charter":              true,
	"cochin":               true,
	"comic sans ms":        true,
	"copperplate":          true,
	"didot":                true,
	"georgia":              true,
	"hiragino mincho pron": true,
	"hoefler text":         true,
	"iowan old style":      true,
	"luminari":             true,
	"marion":               true,
	"marker felt":          true,
	"new york":             true,
	"noteworthy":           true,
	"palatino":             true,
	"party let":            true,
	"pt serif":             true,
	"pt serif caption":     true,
	"rockwell":             true,
	"savoye let":           true,
	"snell roundhand":      true,
	"songti sc":            true,
	"stix two text":        true,
	"superclarendon":       true,
	"times":                true,
	"times new roman":      true,
	"trattatello":          true,
	"zapfino":              true,
}

// classNamed is the class of the family called name, the first the machine has of a list
// that goes on with behind.
func classNamed(name string, behind []string) fallbackClass {
	serif := serifNames[strings.ToLower(name)]
	switch {
	case serif && serifFirst(behind):
		return classNamedSerifBeforeSerif
	case serif:
		return classNamedSerif
	case serifFirst(behind):
		return classSansBeforeSerif
	}

	return classSans
}

// serifFirst reports whether the generic serif comes in families before sans-serif does.
func serifFirst(families []string) bool {
	for _, entry := range families {
		name, quoted := computed.FamilyName(entry)
		switch {
		case quoted:
		case strings.EqualFold(name, genericSerif):
			return true
		case strings.EqualFold(name, genericSans):
			return false
		}
	}

	return false
}
