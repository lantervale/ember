package properties

import "strings"

// Moves reports whether a transition moves something by name, in small letters: all, a
// custom property, a longhand or a shorthand, a logical one too.
func Moves(name string) bool {
	if name == "all" || strings.HasPrefix(name, "--") {
		return true
	}

	physical := Physical(name, Flow{})
	_, isLonghand := Known[physical]

	return isLonghand || Shorthands[physical] != nil
}
