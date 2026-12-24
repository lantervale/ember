package style

// Opacity is how opaque an element is drawn, from 0, clear, to 1.
func Opacity[V NumberValue](value V) Declaration {
	return declareNumber("opacity", value)
}
