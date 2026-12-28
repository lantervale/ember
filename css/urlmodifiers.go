package css

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// The request modifiers a url() takes after its address, in the order the
// computed text writes them.
const (
	fnCrossOrigin    = "cross-origin"
	fnIntegrity      = "integrity"
	fnReferrerPolicy = "referrer-policy"
)

//nolint:gochecknoglobals // what each request modifier of a url() takes
var (
	crossOriginWord    = words("anonymous", "use-credentials")
	referrerPolicyWord = words(
		"no-referrer",
		"no-referrer-when-downgrade",
		"same-origin",
		"origin",
		"strict-origin",
		"origin-when-cross-origin",
		"strict-origin-when-cross-origin",
		"unsafe-url",
	)
	integrityText = term(func(c Component) error {
		if c.Kind == String {
			return nil
		}

		return fmt.Errorf("expected a string, found %q", c.String())
	})
)

// modifiersOf is the modifiers the url() c holds after its address, each
// as the computed text writes it, in the order of modifiersInOrder.
func modifiersOf(c Component) []string {
	if c.Kind != Function {
		return nil
	}
	modifiers := modifiersInOrder(c)
	if len(modifiers) == 0 {
		return nil
	}

	texts := make([]string, len(modifiers))
	for i, m := range modifiers {
		texts[i] = modifierText(m)
	}

	return texts
}

// requestOf is what the modifiers of the url() c ask of its request, a
// keyword in lowercase; a param() asks nothing of it.
func requestOf(c Component) computed.RequestModifiers {
	var request computed.RequestModifiers
	if c.Kind != Function {
		return request
	}
	for _, m := range modifiersInOrder(c) {
		args := items(m.Args)
		if len(args) != 1 {
			continue
		}
		said := args[0].Text
		switch strings.ToLower(m.Text) {
		case fnCrossOrigin:
			request.CrossOrigin = computed.CrossOrigin(strings.ToLower(said))
		case fnIntegrity:
			request.Integrity = said
		case fnReferrerPolicy:
			request.ReferrerPolicy = computed.ReferrerPolicy(strings.ToLower(said))
		}
	}

	return request
}

// modifiersInOrder is the modifiers the url() c holds after its address:
// cross-origin(), then integrity(), then referrer-policy(), whatever order
// they were written in, then each param() in its place.
func modifiersInOrder(c Component) []Component {
	args := items(c.Args)
	if len(args) < 2 {
		return nil
	}

	modifiers := slices.Clone(args[1:])
	slices.SortStableFunc(modifiers, func(a, b Component) int {
		return modifierRank(a) - modifierRank(b)
	})

	return modifiers
}

// modifierRank is where the modifier c stands in the written text: the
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

// modifierText is the modifier c as the computed text writes it: its name
// in lowercase round its argument, a string quoted, a keyword in
// lowercase, the rest as written.
func modifierText(c Component) string {
	args := items(c.Args)
	inner := asWritten(trimSpace(c.Args))
	if len(args) == 1 && args[0].Kind == String {
		inner = cssQuoted(args[0].Text)
	}
	if len(args) == 1 && args[0].Kind == Ident {
		inner = strings.ToLower(args[0].Text)
	}

	return strings.ToLower(c.Text) + "(" + inner + ")"
}

// checkURLModifiers refuses a url() with anything after its address but
// the modifiers css-values names, each at most once and with one argument
// it takes, and param().
func checkURLModifiers(c Component) error {
	args := items(c.Args)
	if len(args) < 2 {
		return nil
	}

	seen := map[string]bool{}
	for _, modifier := range args[1:] {
		if isParam(modifier) {
			continue
		}
		if err := checkRequestModifier(modifier); err != nil {
			return err
		}
		name := strings.ToLower(modifier.Text)
		if seen[name] {
			return fmt.Errorf("url(): %s() is written twice", name)
		}
		seen[name] = true
	}

	return checkURLParams(c)
}

// checkRequestModifier refuses c unless it is cross-origin(), integrity()
// or referrer-policy() round the one argument it takes.
func checkRequestModifier(c Component) error {
	if c.Kind != Function {
		return fmt.Errorf("url(): %q is no modifier", c.String())
	}

	var takes term
	switch strings.ToLower(c.Text) {
	case fnCrossOrigin:
		takes = crossOriginWord
	case fnIntegrity:
		takes = integrityText
	case fnReferrerPolicy:
		takes = referrerPolicyWord
	default:
		return fmt.Errorf("url(): %s() is no modifier", c.Text)
	}

	args := items(c.Args)
	if len(args) != 1 {
		return fmt.Errorf("url(): %s() takes one argument", c.Text)
	}

	return takes(args[0])
}

// modifiedURLText is a url() as the computed text writes it: its address quoted,
// then its request modifiers.
func modifiedURLText(address string, modifiers []string) string {
	words := make([]string, 0, 1+len(modifiers))
	words = append(words, cssQuoted(address))
	words = append(words, modifiers...)

	return fnURL + "(" + strings.Join(words, " ") + ")"
}
