package fonts

import (
	"runtime"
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

// monoNames are the families of macOS it falls back to monospaced faces beside, whatever generic family
// stands behind them, in lower case: Chrome 159's answers on macOS 26.6.
//
//nolint:gochecknoglobals // a table
var monoNames = map[string]bool{
	"andale mono": true,
	"courier":     true,
	"courier new": true,
	"menlo":       true,
	"monaco":      true,
	"pt mono":     true,
}

// classNamed is the class of the family called name, the first the machine has of a list
// that goes on with behind.
func classNamed(name string, behind []string) fallbackClass {
	if classesByGeneric {
		return classOfGeneric(behind)
	}

	if monoNames[strings.ToLower(name)] {
		return classMono
	}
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

// classesByGeneric is whether the platform falls back by the generic family behind a named one, whatever
// the named one looks like: Windows and Linux, where a named family alone has the standard font behind it.
//
//nolint:gochecknoglobals // the platform's, set apart by tests
var classesByGeneric = runtime.GOOS == goosWindows || runtime.GOOS == goosLinux

// localesOfWindows is whether more languages than Chinese, Japanese and Korean have locales of their own.
//
//nolint:gochecknoglobals // the platform's, set apart by tests
var localesOfWindows = runtime.GOOS == goosWindows

// classOfGeneric is the class of the first generic family of families, classNamedAlone without one.
func classOfGeneric(families []string) fallbackClass {
	for _, entry := range families {
		name, quoted := computed.FamilyName(entry)
		switch {
		case quoted:
		case strings.EqualFold(name, genericSans):
			return classSans
		case strings.EqualFold(name, genericSerif):
			return classSerif
		case strings.EqualFold(name, genericMono):
			return classMono
		}
	}

	return classNamedAlone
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
