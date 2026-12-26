package computed

// Unsaid is c with the limits that follow from the others left unsaid: a
// third that is the second, then a second that is auto.
func (c HyphenChars) Unsaid() HyphenChars {
	if c.Count == 3 && c.Limits[2] == c.Limits[1] {
		c.Count = 2
	}
	if c.Count == 2 && c.Limits[1].Auto {
		c.Count = 1
	}

	return c
}
