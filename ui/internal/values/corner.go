package values

// Corner is a corner's radii as a declaration says it, across then down: twice
// the same for a round corner.
type Corner [2]Size

// RoundCorner is the corner of one radius.
func RoundCorner(radius Size) Corner {
	return Corner{radius, radius}
}
