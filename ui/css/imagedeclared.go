//ember:token-free
package css

import "strings"

// imageDeclared is an image given from Go as a declaration says it: none,
// or a url() by its address; "" for a tree the writer cannot say.
func imageDeclared(s specifiedImage) string {
	switch s.Kind {
	case imgNone:
		return kwNone
	case imgAddress:
		return "url(" + cssQuoted(s.Address) + ")"
	case imgGradient, imgFade, imgFunction, imgColour:
	}

	return ""
}

// imagesDeclared is a layered property's images as a declaration says
// them, each layer in turn; "" where one cannot be said.
func imagesDeclared(layers []specifiedImage) string {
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
