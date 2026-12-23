//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/fontfaces"

// fontFaceRule is an @font-face rule of a sheet.
type fontFaceRule struct {
	face fontfaces.Face
	// layer is the @layer the rule stands in, as a place from 1 in its
	// sheet's layers, 0 for none.
	layer int
}

// FontFaces lists the sheet's @font-face rules in order.
func (s *Sheet) FontFaces() []fontfaces.Face {
	if len(s.faces) == 0 {
		return nil
	}

	faces := make([]fontfaces.Face, len(s.faces))
	for i, rule := range s.faces {
		faces[i] = rule.face
	}

	return faces
}

// FontPaletteValues lists the sheet's @font-palette-values rules in
// order.
func (s *Sheet) FontPaletteValues() []fontfaces.Palette { return s.palettes }

// facesIn are faces put in another sheet, whose layers places has each
// of theirs at, within for those in no layer of theirs: that sheet's
// layer an import puts them in, 0 for none.
func facesIn(faces []fontFaceRule, places []int, within int) []fontFaceRule {
	out := make([]fontFaceRule, 0, len(faces))
	for _, f := range faces {
		if f.layer > 0 {
			f.layer = places[f.layer-1]
		} else {
			f.layer = within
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
		out[si] = make([]int32, len(s.faces))
		for fi, f := range s.faces {
			if f.layer > 0 && ranks != nil {
				out[si][fi] = ranks[si][f.layer-1]
			}
		}
	}

	return out
}
