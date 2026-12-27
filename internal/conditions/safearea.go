package conditions

// SafeArea is how far a phone's notch, round corners and home bar reach over a
// Document from each of its edges, in its points, read by
// env(safe-area-inset-top), -right, -bottom and -left.
type SafeArea struct {
	Top, Right, Bottom, Left float32
}
