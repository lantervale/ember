package svg

import "slices"

// sideRight is the value of a textPath's side attribute setting its text
// on the right side of the path, as Chrome draws it from version 158: the
// path runs backwards for it, so the text starts at the path's end and
// hangs on the other side.
const sideRight = "right"

// onRightSide tells whether a textPath's side attribute is the right,
// the word alone: Chrome reads " right " as the left.
func onRightSide(props map[string]string) bool {
	return props["side"] == sideRight
}

// reverse turns the outline round, for the right side: the first point
// becomes the last, each one's distance along is counted from the other
// end.
func (tp *textPath) reverse() {
	total := tp.dist[len(tp.dist)-1]

	slices.Reverse(tp.pts)
	slices.Reverse(tp.dist)
	for i, d := range tp.dist {
		tp.dist[i] = total - d
	}
}
