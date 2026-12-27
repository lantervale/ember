package computed

// Ink is where a text's glyphs draw: along its line, from Start past the
// pen's start, as long as Length; and Above and Below, how far the glyphs
// that lie along the line reach over its baseline and under it, 0 when
// none does.
type Ink struct {
	Start, Length, Above, Below float32
}
