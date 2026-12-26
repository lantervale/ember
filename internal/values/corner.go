package values

// Corner is a corner's radii as a declaration says it, across then down: twice
// the same for a round corner.
type Corner [2]Size

// RoundCorner is the corner of one radius.
func RoundCorner(radius Size) Corner {
	return Corner{radius, radius}
}

// CornerShape is a corner-*-shape as declared: a keyword's or an
// infinity's exponent, else the number or math of numbers of a
// superellipse(), worked out on the element.
type CornerShape struct {
	Exponent float32
	Maths    Dim
	Plain    bool
}
