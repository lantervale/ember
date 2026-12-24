package values

import "github.com/lantervale/ember/ui/internal/computed"

// Track is one grid track size as declared: a length-percentage or a sizing
// keyword for both bounds, or minmax()'s two.
type Track struct {
	Min, Max Size
}

// TrackRepeat is one entry of a track list as declared: its tracks repeated
// Count times (1 for no repeat()), or auto-fill and auto-fit, and the line
// names round them, as computed.TrackRepeat holds them once resolved.
type TrackRepeat struct {
	Count    int
	Repeated bool
	Tracks   []Track
	Before   []string
	After    []string
	Names    [][]string
}

// Template is grid-template-columns or -rows as declared: its track list, or
// a subgrid's line names.
type Template struct {
	Tracks  []TrackRepeat
	Subgrid bool
	Lines   []computed.TrackRepeat
}

// ImageWidth is one side of a border or mask image's width as declared:
// auto, a number of times the slice, a percentage, or a length.
type ImageWidth struct {
	Auto  bool
	Times bool
	Pct   bool
	Value float32
	// Math is a number of border widths worked out on the element, a
	// calc() or a random() of numbers; nil where Value holds the number.
	Math   *Dim
	Length Size
}
