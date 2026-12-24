//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// imageDeclared is an image given from Go as a declaration says it: none,
// or a url() by its address; "" for a tree the writer cannot say.
func imageDeclared(s values.Image) string {
	switch s.Kind {
	case values.ImageNone:
		return kwNone
	case values.ImageAddress:
		return "url(" + cssQuoted(s.Address) + ")"
	case values.ImageGradient, values.ImageFade, values.ImageFunction, values.ImageColour:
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
