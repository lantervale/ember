// Package style holds what an element looks like.
package style

import (
	_ "embed"

	"github.com/lantervale/ember/ui/internal/style/units"
)

//go:embed look.txt
var Look string

// Style is a style: style.Style.
type Style struct{ Width units.Px }
