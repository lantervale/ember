package css

import "github.com/lantervale/ember/internal/computed"

// imageRepeatsOf is a border image's repeat across and down.
func imageRepeatsOf(v []Component) [2]computed.ImageRepeat {
	of := func(c Component) computed.ImageRepeat {
		switch {
		case isWord(c, kwRepeat):
			return computed.RepeatTile
		case isWord(c, "round"):
			return computed.RepeatRound
		case isWord(c, "space"):
			return computed.RepeatSpace
		}
		return computed.RepeatStretch
	}
	across := of(v[0])
	down := across
	if len(v) > 1 {
		down = of(v[1])
	}
	return [2]computed.ImageRepeat{across, down}
}
