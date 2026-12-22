// Package media describes what a style asks of its surroundings: plain
// values a Document fills in, which say nothing of the language that
// asks.
package media

// FontUnits are what the units that read a font stand for in one, in
// points: its x-height (ex), the advance of its zero (ch), the height of
// its capitals (cap), the advance of its 水 (ic) and the height of its
// normal line (lh); and its ascent and descent, which place a drop cap.
type FontUnits struct{ Ex, Ch, Cap, Ic, Line, Ascent, Descent float32 }
