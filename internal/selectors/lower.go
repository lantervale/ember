package selectors

import "strings"

// ASCIILower is s with its ASCII letters lowered, as CSS folds the case of
// names: no other letter, such as the Kelvin sign, stands for one of them.
func ASCIILower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}

		return r
	}, s)
}
