package cascade

import "github.com/lantervale/ember/internal/rules"

// FontFaceRanks are the cascade layer ranks of the @font-face rules of
// sheets, sheet by sheet in the order of their FontFaces: 0 for a rule in
// no layer, which wins over every layer's, else its layer's depth, 1 for
// the layer that wins over the others.
func FontFaceRanks(sheets []*rules.Sheet) [][]int32 {
	ranks := layerRanks(sheets)
	out := make([][]int32, len(sheets))
	for si, s := range sheets {
		out[si] = make([]int32, len(s.Faces))
		for fi, f := range s.Faces {
			if f.Layer > 0 && ranks != nil {
				out[si][fi] = ranks[si][f.Layer-1]
			}
		}
	}

	return out
}
