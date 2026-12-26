//ember:token-free
package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// outside names properties a browser knows that the subset leaves out,
// with why.
//
//nolint:gochecknoglobals // unsupported properties' advice
var outside = map[string]string{
	"word-wrap":       "word-wrap is the old name of overflow-wrap",
	"grid-gap":        "grid-gap is the old name of gap",
	"grid-row-gap":    "grid-row-gap is the old name of row-gap",
	"grid-column-gap": "grid-column-gap is the old name of column-gap",
	"box-flex":        "old flexbox is not supported; use flex",
	"zoom":            "zoom is not supported; use transform: scale()",
}

// oldNames are the names of outside a browser's sheet reads as the plain property they
// were renamed to, as Chrome does.
//
//nolint:gochecknoglobals,goconst // lookup table
var oldNames = map[string]string{
	"word-wrap":       "overflow-wrap",
	"grid-gap":        computed.ShortGap,
	"grid-row-gap":    "row-gap",
	"grid-column-gap": "column-gap",
}

// checkProperty returns why name can't be used, or "" when it can.
func checkProperty(name string) string {
	if strings.HasPrefix(name, "--") {
		return ""
	}
	if _, ok := properties.Known[name]; ok {
		return ""
	}
	if _, ok := properties.Shorthands[name]; ok {
		return ""
	}
	if why, ok := outside[name]; ok {
		return why
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Sprintf("vendor-prefixed property %q is not supported", name)
	}
	return fmt.Sprintf("unknown property %q", name)
}
