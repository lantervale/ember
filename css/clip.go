package css

import (
	"errors"
	"fmt"
	"slices"

	"github.com/lantervale/ember/internal/values"
)

// checkClip takes auto or rect() of four edges, each a length or auto,
// all split by commas or all by whitespace, as Chrome takes them
// (decision 0246).
func checkClip(v []Component) error {
	_, err := readClipRect(v)
	return err
}

// readClipRectValue reads a clip value as its described entry does.
func readClipRectValue(v []Component) (values.ClipRect, bool) {
	r, err := readClipRect(v)

	return r, err == nil
}

// rectEdges are rect()'s four arguments, split by commas or, where it
// has none, by whitespace; a mix of the two is an error.
func rectEdges(args []Component) ([]Component, error) {
	isComma := func(c Component) bool { return c.Kind == Comma }
	var edges []Component
	if slices.ContainsFunc(args, isComma) {
		for _, part := range splitOn(args, isComma) {
			part = items(part)
			if len(part) != 1 {
				return nil, errors.New("expected four values all split by commas or all by spaces")
			}
			edges = append(edges, part[0])
		}
	} else {
		edges = items(args)
	}
	if len(edges) != 4 {
		return nil, fmt.Errorf("expected 4 values, found %d", len(edges))
	}
	return edges, nil
}
