package computed

// Side is the side at place i, in the order of CSS: top, right, bottom, left.
func (s *Sides[T]) Side(i int) *T {
	switch i {
	case 0:
		return &s.Top
	case 1:
		return &s.Right
	case 2:
		return &s.Bottom
	}

	return &s.Left
}
