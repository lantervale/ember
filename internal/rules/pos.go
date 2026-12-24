package rules

// Pos is a place in a source: 1-based line and column, counted in runes.
type Pos struct {
	Line, Col int
}
