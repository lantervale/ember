package computed

// Ink is where a text's glyphs draw: along its line, from Start past the
// pen's start, as long as Length; and Below, how far the glyphs that lie
// along the line reach under its baseline, 0 when none does.
type Ink struct {
	Start, Length, Below float32
}
