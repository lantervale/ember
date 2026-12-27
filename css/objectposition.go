package css

import (
	"errors"
	"slices"
)

const propObjectPosition = "object-position"

var _ = specifiedForm(propObjectPosition, positionForm)

var errThreeValues = errors.New("a position takes one, two or four values")

// positionForm is a specified position as Chrome serializes it: across, then down, the
// one not given center.
func positionForm(v []Component) string {
	given := items(v)
	if checkPlace(given) != nil {
		return specifiedText(propObjectPosition, v)
	}

	half := (len(given) + 1) / 2
	across, down := given[:half], given[half:]
	if len(down) == 0 {
		down = []Component{word(kwCenter)}
	}
	if isYEdge(across[0]) || isXEdge(down[0]) {
		across, down = down, across
	}
	ordered := append(slices.Clone(across), down...)

	return specifiedText(propObjectPosition, spaced(ordered...))
}
