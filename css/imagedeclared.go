//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// imageDeclared is an image given from Go as a declaration says it: none,
// a url() by its address, or a gradient; "" for a tree the writer cannot say.
func imageDeclared(s values.Image) string {
	switch s.Kind {
	case values.ImageNone:
		return kwNone
	case values.ImageAddress:
		return "url(" + cssQuoted(s.Address) + ")"
	case values.ImageGradient:
		return gradientDeclared(s.Gradient)
	case values.ImageFade, values.ImageFunction, values.ImageColour, values.ImageSet,
		values.ImageFiltered:
	}

	return ""
}

// imagesDeclared is a layered property's images as a declaration says
// them, each layer in turn; "" where one cannot be said.
func imagesDeclared(layers []values.Image) string {
	if len(layers) == 0 {
		return ""
	}
	texts := make([]string, len(layers))
	for i, layer := range layers {
		texts[i] = imageDeclared(layer)
		if texts[i] == "" {
			return ""
		}
	}

	return strings.Join(texts, ", ")
}

// gradientDeclared is a gradient's declaration: its own words, then its stops,
// each a colour and where it stands; "" for a gradient of an explicit radial size
// or a hint, which no declaration says.
func gradientDeclared(g *values.Gradient) string {
	prelude, ok := preludeDeclared(g)
	if !ok {
		return ""
	}

	var parts []string
	if prelude != "" {
		parts = append(parts, prelude)
	}
	for _, stop := range g.Stops {
		text := stopDeclared(g.Kind, stop)
		if text == "" {
			return ""
		}
		parts = append(parts, text)
	}

	return gradientName(g.Kind, g.Repeating) + "(" + strings.Join(parts, ", ") + ")"
}

// sideOfAngle is the side a linear gradient goes to, by its angle.
//
//nolint:gochecknoglobals // lookup table
var sideOfAngle = map[float32]string{
	0:   kwTop,
	90:  kwRight,
	270: kwLeft,
}

// stopDeclared is a stop of a gradient, placed along its line, or round the turn
// of a conic one; a transition hint is its place alone.
func stopDeclared(kind computed.GradientKind, stop values.Stop) string {
	place := sizeDeclared(stop.At)
	if kind == computed.ConicGradient {
		place = turnDeclared(stop.Turn)
	}
	if stop.Hint {
		return place
	}

	colour := colourDeclared(stop.Colour)
	if colour == "" || !stop.Placed {
		return colour
	}
	if place == "" {
		return ""
	}

	return colour + " " + place
}
