package fonts

import "strings"

// serifNames are the families of macOS it falls back to serif faces beside, in lower case:
// Chrome 158's answers on macOS 26, asked family by family, since the fonts do not say it
// themselves.
//
//nolint:gochecknoglobals // a table
var serifNames = map[string]bool{
	"american typewriter": true,
	"athelas":             true,
	"baskerville":         true,
	"big caslon":          true,
	"bodoni 72":           true,
	"bradley hand":        true,
	"chalkboard":          true,
	"charter":             true,
	"cochin":              true,
	"comic sans ms":       true,
	"copperplate":         true,
	"didot":               true,
	"georgia":             true,
	"hoefler text":        true,
	"iowan old style":     true,
	"luminari":            true,
	"marion":              true,
	"noteworthy":          true,
	"palatino":            true,
	"pt serif":            true,
	"rockwell":            true,
	"savoye let":          true,
	"snell roundhand":     true,
	"stix two text":       true,
	"superclarendon":      true,
	"times":               true,
	"times new roman":     true,
	"zapfino":             true,
}

// classNamed is the class of the family called name.
func classNamed(name string) fallbackClass {
	if serifNames[strings.ToLower(name)] {
		return classNamedSerif
	}

	return classSans
}
