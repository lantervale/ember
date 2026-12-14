package css

import (
	"fmt"
	"strconv"
	"strings"
)

// random() is read as Chrome 158 reads it (CSS Values 5): an optional
// sharing key, then a minimum, a maximum and an optional step, all of
// one type. The key is fixed <number [0,1]>, auto, or a <dashed-ident>,
// element-scoped and one scope (property-scoped, property-index-scoped
// or a ua- identifier), each once and in any order. Where it is
// declared a random() takes the key Chrome writes for it (keyRandoms),
// which the cascade then reads on each element (randomKey).

// The words of random()'s sharing key.
const (
	kwElementScoped       = "element-scoped"
	kwPropertyScoped      = "property-scoped"
	kwPropertyIndexScoped = "property-index-scoped"
	uaPrefix              = "ua-"
)

// randomSharing is a random()'s sharing key as written.
type randomSharing struct {
	// fixed is the value after fixed, nil when the key is not fixed.
	fixed []Component
	// name is the <dashed-ident>, scope property-scoped,
	// property-index-scoped or a ua- identifier.
	name, scope string
	element     bool
}

// readRandomSharing reads part, random()'s first argument, as a sharing
// key; false when it is not one.
func readRandomSharing(part []Component) (randomSharing, bool) {
	words := items(part)
	if len(words) == 0 {
		return randomSharing{}, false
	}
	if isExactWord(words[0], kwFixed) {
		rest := trim(trim(part)[1:])
		if len(rest) == 0 {
			return randomSharing{}, false
		}
		d, err := parseCalc(randomPlaceholders(rest))
		if err != nil || d.typ != typeNumber {
			return randomSharing{}, false
		}
		if n, ok := d.constant(); ok && (n < 0 || n > 1) {
			return randomSharing{}, false
		}
		return randomSharing{fixed: rest}, true
	}
	if len(words) == 1 && isExactWord(words[0], kwAuto) {
		return randomSharing{}, true
	}
	var s randomSharing
	for _, w := range words {
		if w.Kind != Ident {
			return randomSharing{}, false
		}
		switch {
		case strings.HasPrefix(w.Text, "--"):
			if s.name != "" {
				return randomSharing{}, false
			}
			s.name = w.Text
		case w.Text == kwElementScoped:
			if s.element {
				return randomSharing{}, false
			}
			s.element = true
		case w.Text == kwPropertyScoped || w.Text == kwPropertyIndexScoped ||
			strings.HasPrefix(w.Text, uaPrefix) && len(w.Text) > len(uaPrefix):
			if s.scope != "" {
				return randomSharing{}, false
			}
			s.scope = w.Text
		default:
			return randomSharing{}, false
		}
	}
	return s, true
}

func isExactWord(c Component, w string) bool { return c.Kind == Ident && c.Text == w }

// randomParts are random() c's sharing key, whether one is written, and
// its other arguments.
func randomParts(c Component) (randomSharing, bool, [][]Component) {
	parts := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma })
	if len(parts) == 0 {
		return randomSharing{}, false, nil
	}
	if s, ok := readRandomSharing(parts[0]); ok {
		return s, true, parts[1:]
	}
	return randomSharing{}, false, parts
}

// checkRandoms reports the first random() in v that is not one.
func checkRandoms(v []Component) error {
	for _, c := range v {
		if c.Kind != Function {
			continue
		}
		if isFn(c, fnRandom) {
			if err := checkRandom(c); err != nil {
				return err
			}
		}
		if err := checkRandoms(c.Args); err != nil {
			return err
		}
	}
	return nil
}

// checkRandom checks random() c: its key, then two or three
// calculations of one type.
func checkRandom(c Component) error {
	_, _, args := randomParts(c)
	if len(args) < 2 || len(args) > 3 {
		return fmt.Errorf("random() takes a minimum, a maximum and a step")
	}
	var typ dimType
	for i, arg := range args {
		if len(trim(arg)) == 0 {
			return fmt.Errorf("random() has an empty argument")
		}
		d, err := parseCalc(randomPlaceholders(arg))
		if err != nil {
			return fmt.Errorf("random(): %w", err)
		}
		if i == 0 {
			typ = d.typ
			continue
		}
		t, ok := unify(typ, d.typ)
		if !ok {
			return fmt.Errorf("random() takes values of one type, found %s and %s", typ, d.typ)
		}
		typ = t
	}
	return nil
}

// randomPlaceholders is v with each random() made one the math parser
// reads without an element: fixed at 0, so of its type.
func randomPlaceholders(v []Component) []Component {
	if !hasRandom(v) {
		return v
	}
	out := make([]Component, len(v))
	copy(out, v)
	for i, c := range out {
		if c.Kind != Function {
			continue
		}
		if isFn(c, fnRandom) {
			_, _, args := randomParts(c)
			key := []Component{word(kwFixed), {Token: Token{Kind: Whitespace, Text: " "}},
				{Token: Token{Kind: Number, Num: 0, Int: true}}}
			out[i].Args = joinArgs(key, args, randomPlaceholders)
			continue
		}
		out[i].Args = randomPlaceholders(c.Args)
	}
	return out
}

// randomMinimums is v with each random() its minimum, in calc().
func randomMinimums(v []Component) []Component {
	if !hasRandom(v) {
		return v
	}
	out := make([]Component, len(v))
	copy(out, v)
	for i, c := range out {
		if c.Kind != Function {
			continue
		}
		if isFn(c, fnRandom) {
			_, _, args := randomParts(c)
			if len(args) > 0 {
				out[i] = Component{Token: Token{Kind: Function, Text: fnCalc}, Args: randomMinimums(trim(args[0]))}
			}
			continue
		}
		out[i].Args = randomMinimums(c.Args)
	}
	return out
}

// joinArgs is key and args joined by commas, each arg passed through f.
func joinArgs(key []Component, args [][]Component, f func([]Component) []Component) []Component {
	out := append([]Component(nil), key...)
	for _, a := range args {
		if len(out) > 0 {
			out = append(out, Component{Token: Token{Kind: Comma, Text: ","}})
		}
		out = append(out, f(a)...)
	}
	return out
}

func hasRandom(v []Component) bool {
	for _, c := range v {
		if c.Kind == Function && (isFn(c, fnRandom) || hasRandom(c.Args)) {
			return true
		}
	}
	return false
}

// onlyRandom reports whether random() is the only function in v the
// cascade substitutes.
func onlyRandom(v []Component) bool {
	for _, c := range v {
		if c.Kind != Function {
			continue
		}
		if substitutes(c) && !isFn(c, fnRandom) {
			return false
		}
		if !onlyRandom(c.Args) {
			return false
		}
	}
	return true
}

// randomFits reports whether the property name takes v, its random()s
// in it: as calculations of their type, or, for a grammar that reads no
// math function there, as their minimums.
func randomFits(name string, v []Component) bool {
	return validate(name, randomPlaceholders(v)) == nil || validate(name, randomMinimums(v)) == nil
}

// keyRandoms is v, the value of the property prop, with each random()
// given the key Chrome writes where it is declared: element-scoped and
// ua-<prop>-<n> where none is written or auto, ua-<prop> for
// property-scoped, ua-<prop>-<n> for property-index-scoped, n the
// random()'s place among the value's from 1.
func keyRandoms(v []Component, prop string) []Component {
	at := 0
	return keyRandomsAt(v, prop, &at)
}

func keyRandomsAt(v []Component, prop string, at *int) []Component {
	if !hasRandom(v) {
		return v
	}
	out := make([]Component, len(v))
	copy(out, v)
	for i, c := range out {
		if c.Kind != Function {
			continue
		}
		if !isFn(c, fnRandom) {
			out[i].Args = keyRandomsAt(c.Args, prop, at)
			continue
		}
		s, keyed, args := randomParts(c)
		var key []Component
		if s.fixed != nil {
			key = append([]Component{word(kwFixed), wsComp()}, keyRandomsAt(s.fixed, prop, at)...)
		} else {
			*at++
			key = s.written(prop, *at, keyed)
		}
		out[i].Args = joinArgs(key, args, func(a []Component) []Component { return keyRandomsAt(a, prop, at) })
	}
	return out
}

func wsComp() Component { return Component{Token: Token{Kind: Whitespace, Text: " "}} }

// written is the key s as Chrome writes it, at the place n of a value
// of prop; keyed false where none was written.
func (s randomSharing) written(prop string, n int, keyed bool) []Component {
	var words []string
	if s.name != "" {
		words = append(words, s.name)
	}
	scope := s.scope
	element := s.element
	if !keyed || s.name == "" && !s.element && s.scope == "" {
		element, scope = true, kwPropertyIndexScoped
	}
	if element {
		words = append(words, kwElementScoped)
	}
	switch scope {
	case kwPropertyScoped:
		words = append(words, uaPrefix+prop)
	case kwPropertyIndexScoped:
		words = append(words, uaPrefix+prop+"-"+strconv.Itoa(n))
	case "":
	default:
		words = append(words, scope)
	}
	out := make([]Component, 0, 2*len(words))
	for i, w := range words {
		if i > 0 {
			out = append(out, wsComp())
		}
		out = append(out, Component{Token: Token{Kind: Ident, Text: w}})
	}
	return out
}

// randomSpecified writes random() c, of the property name, as Chrome
// writes its specified value: its key, then its arguments simplified.
func randomSpecified(name string, c Component) string {
	s, keyed, args := randomParts(c)
	out := make([]string, 0, len(args)+1)
	if keyed {
		if s.fixed != nil {
			out = append(out, kwFixed+" "+randomArgSpecified(name, s.fixed))
		} else {
			var b strings.Builder
			for _, w := range items(trim(c.Args)) {
				if w.Kind == Comma {
					break
				}
				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(identifier(w.Text))
			}
			out = append(out, b.String())
		}
	}
	for _, a := range args {
		out = append(out, randomArgSpecified(name, a))
	}
	return strings.ToLower(c.Text) + "(" + strings.Join(out, ", ") + ")"
}

// randomArgSpecified writes one of random()'s arguments: a calculation
// simplified, written bare, else as the property writes it.
func randomArgSpecified(name string, arg []Component) string {
	arg = trim(arg)
	if !hasRandom(arg) && len(arg) > 0 {
		if n, ok := calcSumOf(arg); ok {
			return calcText(simplifyCalc(n), true)
		}
	}
	return specifiedText(name, arg)
}
