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
	case values.ImageFade, values.ImageFunction, values.ImageColour:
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

// gradientDeclared is a linear gradient toward a side or at an angle, or a radial one
// to the farthest corner of an ellipse, its stops each a colour and where it stands; ""
// for any other gradient.
func gradientDeclared(g *values.Gradient) string {
	round := g.Circle || g.Size != computed.FarthestCorner || len(g.Sizes) > 0 || g.At != nil
	towardCorner := g.Corner != [2]int8{}
	if g.Kind == computed.ConicGradient || round || towardCorner || g.Method != nil {
		return ""
	}

	var parts []string
	switch {
	case g.Angled && g.Angle != nil:
		parts = append(parts, angleDeclared(*g.Angle))
	case g.Toward:
		parts = append(parts, kwTo+" "+sideOfAngle[g.SideAngle])
	}
	for _, stop := range g.Stops {
		text := stopDeclared(stop)
		if text == "" {
			return ""
		}
		parts = append(parts, text)
	}

	return gradientNames[g.Kind] + "(" + strings.Join(parts, ", ") + ")"
}

// sideOfAngle is the side a linear gradient goes to, by its angle.
//
//nolint:gochecknoglobals // lookup table
var sideOfAngle = map[float32]string{
	0:   kwTop,
	90:  kwRight,
	270: kwLeft,
}

// stopDeclared is a stop of a gradient; "" for a hint between two.
func stopDeclared(stop values.Stop) string {
	if stop.Hint {
		return ""
	}

	colour := colourDeclared(stop.Colour)
	if colour == "" || !stop.Placed {
		return colour
	}
	place := sizeDeclared(stop.At)
	if place == "" {
		return ""
	}

	return colour + " " + place
}
