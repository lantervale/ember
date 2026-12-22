// Package computed holds what an element looks like.
package computed

import (
	_ "embed"

	"github.com/lantervale/ember/ui/internal/computed/units"
)

//go:embed look.txt
var Look string

// Style is a style: style.Style.
type Style struct{ Width units.Px }
