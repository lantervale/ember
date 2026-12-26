package computed

// AxisOf is the axis the letter name stands for in a transform, x, y or z, in
// either case; false for any other word.
func AxisOf(name string) ([3]float32, bool) {
	switch name {
	case "x", "X":
		return [3]float32{1, 0, 0}, true
	case "y", "Y":
		return [3]float32{0, 1, 0}, true
	case "z", "Z":
		return [3]float32{0, 0, 1}, true
	}

	return [3]float32{}, false
}
