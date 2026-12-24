package agent

import _ "embed"

//go:embed pictures/select-arrow.png
var selectArrow []byte

// Pictures are the pictures the default sheet names by an address of its
// own, the bytes of each: "ember:select-arrow", the select's chevron, a
// 10×6 PNG.
func Pictures() map[string][]byte {
	return map[string][]byte{"ember:select-arrow": selectArrow}
}
