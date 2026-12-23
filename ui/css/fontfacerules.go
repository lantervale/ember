//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/rules"

// facesIn are faces put in another sheet, whose layers places has each
// of theirs at, within for those in no layer of theirs: that sheet's
// layer an import puts them in, 0 for none.
func facesIn(faces []rules.SheetFontFace, places []int, within int) []rules.SheetFontFace {
	out := make([]rules.SheetFontFace, 0, len(faces))
	for _, f := range faces {
		if f.Layer > 0 {
			f.Layer = places[f.Layer-1]
		} else {
			f.Layer = within
		}
		out = append(out, f)
	}

	return out
}

// placeIn is the place places gives layer at, 0 for none.
func placeIn(places []int, at int) int {
	if at <= 0 {
		return 0
	}

	return places[at-1]
}

// FontFaceRanks are the cascade layer ranks of the @font-face rules of
// sheets, sheet by sheet in the order of their FontFaces: 0 for a rule in
// no layer, which wins over every layer's, else its layer's depth, 1 for
// the layer that wins over the others.
func FontFaceRanks(sheets []*Sheet) [][]int32 {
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
