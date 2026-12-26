package css

import (
	"slices"
	"strings"
)

// The request modifiers a url() takes after its address, in the order the
// computed text writes them.
const (
	fnCrossOrigin    = "cross-origin"
	fnIntegrity      = "integrity"
	fnReferrerPolicy = "referrer-policy"
)

// modifiersOf is the request modifiers the url() c holds after its
// address, each as the computed text writes it: cross-origin(), then
// integrity(), then referrer-policy(), whatever order they were written
// in, then any other modifier, a function or a plain word, in its place.
func modifiersOf(c Component) []string {
	if c.Kind != Function {
		return nil
	}
	args := items(c.Args)
	if len(args) < 2 {
		return nil
	}

	var modifiers []Component
	for _, arg := range args[1:] {
		if arg.Kind == Function || arg.Kind == Ident {
			modifiers = append(modifiers, arg)
		}
	}
	slices.SortStableFunc(modifiers, func(a, b Component) int {
		return modifierRank(a) - modifierRank(b)
	})

	texts := make([]string, len(modifiers))
	for i, m := range modifiers {
		texts[i] = modifierText(m)
	}

	return texts
}

// modifierRank is where the modifier c stands in the computed text: the
// three the specification names in its order, any other after them.
func modifierRank(c Component) int {
	switch strings.ToLower(c.Text) {
	case fnCrossOrigin:
		return 0
	case fnIntegrity:
		return 1
	case fnReferrerPolicy:
		return 2
	}

	return 3
}

// modifierText is the modifier c as the computed text writes it: a word
// as written; a function's name in lowercase round its argument, a string
// quoted, the rest as written.
func modifierText(c Component) string {
	if c.Kind == Ident {
		return c.Text
	}
	args := items(c.Args)
	inner := asWritten(trimSpace(c.Args))
	if len(args) == 1 && args[0].Kind == String {
		inner = cssQuoted(args[0].Text)
	}

	return strings.ToLower(c.Text) + "(" + inner + ")"
}

// modifiedURLText is a url() as the computed text writes it: its address quoted,
// then its request modifiers.
func modifiedURLText(address string, modifiers []string) string {
	words := make([]string, 0, 1+len(modifiers))
	words = append(words, cssQuoted(address))
	words = append(words, modifiers...)

	return fnURL + "(" + strings.Join(words, " ") + ")"
}
