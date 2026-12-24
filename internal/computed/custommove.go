package computed

// CustomMove moves a custom property between a and b, two of its computed
// values, on the styles they were computed for: the value t of the way from
// a to b where the property's registration has them move, true; the end
// nearer t where they flip instead, as a discrete property does, false. The
// language gives the engine one for each registered property.
type CustomMove func(a, b any, t float32, from, to *Computed) (any, bool)
