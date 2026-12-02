package css

import (
	"strconv"
	"strings"
)

// anPlusB reads the argument of :nth-child() and its kin as CSS Syntax's
// An+B microsyntax has it: odd, even, an integer, or An+B with the
// whitespace it allows, around the sign of B and nowhere else.
func anPlusB(args []Component) (int, int, bool) {
	cs := trim(args)
	if len(cs) == 0 {
		return 0, 0, false
	}
	first := cs[0]
	rest := cs[1:]
	switch {
	case first.Kind == Ident && asciiLower(first.Text) == "odd":
		return 2, 1, len(rest) == 0
	case first.Kind == Ident && asciiLower(first.Text) == "even":
		return 2, 0, len(rest) == 0
	case first.Kind == Number:
		return 0, int(first.Num), first.Int && len(rest) == 0
	case first.Kind == Dimension:
		if !first.Int {
			return 0, 0, false
		}
		return withB(int(first.Num), first.Unit, rest)
	case first.Kind == Ident && strings.HasPrefix(first.Text, "-"):
		return withB(-1, first.Text[1:], rest)
	case first.Kind == Ident:
		return withB(1, first.Text, rest)
	case first.Kind == Delim && first.Text == "+":
		// +n: the sign leans on the n, with no space between
		if len(rest) == 0 || rest[0].Kind != Ident || strings.HasPrefix(rest[0].Text, "-") {
			return 0, 0, false
		}
		return withB(1, rest[0].Text, rest[1:])
	}
	return 0, 0, false
}

// withB reads what follows A: n, then B written apart; n- then B's
// digits apart; or n- and B's digits in one token.
func withB(a int, unit string, rest []Component) (int, int, bool) {
	unit = asciiLower(unit)
	switch {
	case unit == "n":
		b, ok := signedB(rest)
		return a, b, ok
	case unit == "n-":
		b, ok := signlessInteger(trim(rest))
		return a, -b, ok
	case strings.HasPrefix(unit, "n-"):
		b, err := strconv.Atoi(unit[2:])
		digits := err == nil && !strings.ContainsAny(unit[2:], "+-")
		return a, -b, digits && len(trim(rest)) == 0
	}
	return 0, 0, false
}

// signedB reads B after n: nothing, a signed integer, or a sign and a
// signless integer, spaces between them.
func signedB(rest []Component) (int, bool) {
	cs := trim(rest)
	if len(cs) == 0 {
		return 0, true
	}
	first := cs[0]
	switch {
	case first.Kind == Number && first.Int && isSigned(first.Text):
		return int(first.Num), len(cs) == 1
	case first.Kind == Delim && (first.Text == "+" || first.Text == "-"):
		b, ok := signlessInteger(trim(cs[1:]))
		if first.Text == "-" {
			b = -b
		}
		return b, ok
	}
	return 0, false
}

// signlessInteger reads cs as one integer written without a sign.
func signlessInteger(cs []Component) (int, bool) {
	if len(cs) != 1 {
		return 0, false
	}
	n := cs[0]
	if n.Kind != Number || !n.Int || isSigned(n.Text) {
		return 0, false
	}
	return int(n.Num), true
}

func isSigned(text string) bool {
	return strings.HasPrefix(text, "+") || strings.HasPrefix(text, "-")
}

// anPlusBText is An+B as CSSOM writes it: B alone when A is 0, n for
// 1n, -n for -1n, and B's sign before it.
func anPlusBText(a, b int) string {
	if a == 0 {
		return strconv.Itoa(b)
	}
	var text string
	switch a {
	case 1:
		text = "n"
	case -1:
		text = "-n"
	default:
		text = strconv.Itoa(a) + "n"
	}
	switch {
	case b > 0:
		text += "+" + strconv.Itoa(b)
	case b < 0:
		text += strconv.Itoa(b)
	}
	return text
}
