//ember:token-free
package css

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// identDeclared is name as a CSS identifier: itself where it is one, else with each
// letter an identifier cannot hold there escaped, as CSSOM serialises one.
func identDeclared(name string) string {
	if isIdentifier(name) {
		return name
	}

	var written strings.Builder
	for i, letter := range name {
		written.WriteString(identLetter(name, i, letter))
	}

	return written.String()
}

// identLetter is letter, at i in name, as an identifier holds it.
func identLetter(name string, i int, letter rune) string {
	isDigit := letter >= '0' && letter <= '9'
	afterDash := i == 1 && name[0] == '-'

	switch {
	case letter == 0:
		return string(utf8.RuneError)
	case letter < ' ' || letter == 0x7f, isDigit && (i == 0 || afterDash):
		return `\` + strconv.FormatInt(int64(letter), 16) + " "
	case letter == '-' && name != "-", isDigit, letter == '_', letter >= utf8.RuneSelf,
		letter >= 'a' && letter <= 'z', letter >= 'A' && letter <= 'Z':
		return string(letter)
	default:
		return `\` + string(letter)
	}
}
