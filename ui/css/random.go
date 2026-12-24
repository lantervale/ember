package css

import (
	"github.com/lantervale/ember/internal/values"

	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/selectors"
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
		if err != nil || d.Type() != typeNumber {
			return randomSharing{}, false
		}
		if len(rest) == 1 && rest[0].Kind == Number && (rest[0].Num < 0 || rest[0].Num > 1) {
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
func checkRandoms(v []Component) error { return checkRandomsIn(v, false) }

// checkRandomsIn is checkRandoms, channels true inside a relative colour,
// whose channel keywords a random() may take.
func checkRandomsIn(v []Component, channels bool) error {
	for _, c := range v {
		if c.Kind != Function {
			continue
		}
		if isFn(c, fnRandom) {
			if err := checkRandom(c, channels); err != nil {
				return err
			}
		}
		inner := channels
		if args := items(c.Args); len(args) > 0 && isWord(args[0], "from") {
			inner = true
		}
		if err := checkRandomsIn(c.Args, inner); err != nil {
			return err
		}
	}
	return nil
}

// channelsAsNumbers is v with its keywords that are no math constant
// numbers, as a relative colour's channels are.
func channelsAsNumbers(v []Component) []Component {
	out := make([]Component, len(v))
	copy(out, v)
	for i, c := range out {
		switch {
		case c.Kind == Ident && !isWord(c, "e", "pi", "infinity", "-infinity", "nan"):
			out[i] = Component{Token: Token{Kind: Number, Num: 0, Int: true}}
		case c.Kind == Function:
			out[i].Args = channelsAsNumbers(c.Args)
		}
	}
	return out
}

// checkRandom checks random() c: its key, then two or three
// calculations of one type, channels as numbers where they are taken.
func checkRandom(c Component, channels bool) error {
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
		if err != nil && channels {
			d, err = parseCalc(randomPlaceholders(channelsAsNumbers(arg)))
		}
		if err != nil {
			return fmt.Errorf("random(): %w", err)
		}
		if i == 0 {
			typ = d.Type()
			continue
		}
		t, ok := values.Unify(typ, d.Type())
		if !ok {
			return fmt.Errorf("random() takes values of one type, found %s and %s", typ, d.Type())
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
			if len(args) == 0 {
				continue
			}
			if least := trim(args[0]); len(least) == 1 && least[0].Kind != Function {
				out[i] = least[0]
			} else {
				out[i] = Component{Token: Token{Kind: Function, Text: fnCalc}, Args: randomMinimums(least)}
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
		out = append(out, randomKeySpecified(name, s, c))
	}
	for _, a := range args {
		out = append(out, randomArgSpecified(name, a))
	}
	return strings.ToLower(c.Text) + "(" + strings.Join(out, ", ") + ")"
}

// randomKeySpecified writes the key s of random() c: fixed and its
// number, or its words as written.
func randomKeySpecified(name string, s randomSharing, c Component) string {
	if s.fixed != nil {
		fixed := trim(s.fixed)
		if len(fixed) == 1 && fixed[0].Kind == Function {
			return kwFixed + " " + specifiedComponent(name, fixed[0])
		}
		return kwFixed + " " + randomArgSpecified(name, fixed)
	}
	var b strings.Builder
	for _, w := range items(trim(c.Args)) {
		if w.Kind == Comma {
			break
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(selectors.Identifier(w.Text))
	}
	return b.String()
}

// randomArgSpecified writes one of random()'s arguments: a calculation
// simplified, written as a node of one (a sum in parentheses), else as
// the property writes it.
func randomArgSpecified(name string, arg []Component) string {
	arg = trim(arg)
	if !hasRandom(arg) && len(arg) > 0 {
		if n, ok := (mathScope{}).sumOf(arg); ok {
			return calcText(simplifyCalc(n), false)
		}
	}
	return specifiedText(name, arg)
}

// randomLiteral is random() c, keyed fixed on the element, as the value
// it works out to where nothing is left to resolve: a number, in calc()
// where wrap and it is no integer, a length in px, an angle in deg or a
// time in s; false where it reads a percentage or a relative unit, or is
// not finite, left to the math that takes it.
func (r reader) randomLiteral(c Component, wrap bool) (Component, bool) {
	parts := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma })
	for i := 1; i < len(parts); i++ {
		// lengths in em, rem or the viewport's units worked out, so
		// that their order is known
		if a, err := parseCalc(parts[i]); err == nil && a.Type() == typeLength {
			a = a.Absolute(r.on.Units(&a))
			if px, known := a.Constant(); known {
				parts[i] = []Component{{Token: Token{Kind: Dimension, Num: px, Unit: "px"}}}
			}
		}
	}

	return literalRandom(parts, wrap)
}

// literalRandom is a random() of the arguments parts, as randomLiteral gives it.
func literalRandom(parts [][]Component, wrap bool) (Component, bool) {
	d, err := parseRandom(parts)
	if err != nil {
		return Component{}, false
	}
	v, ok := d.Constant()
	if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
		return Component{}, false
	}
	var unit string
	switch d.Type() {
	case typeNumber:
		if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
			return Component{Token: Token{Kind: Number, Num: v, Int: true, Text: strconv.FormatFloat(v, 'f', -1, 64)}}, true
		}
		n := Component{Token: Token{Kind: Number, Num: v, Text: strconv.FormatFloat(v, 'g', -1, 64)}}
		if !wrap {
			return n, true
		}
		return Component{Token: Token{Kind: Function, Text: fnCalc}, Args: []Component{n}}, true
	case typeLength:
		unit = "px"
	case typeAngle:
		unit = unitDeg
	case typeTime:
		unit = "s"
	default:
		return Component{}, false
	}
	return Component{Token: Token{Kind: Dimension, Num: v, Unit: unit,
		Text: strconv.FormatFloat(v, 'g', -1, 64)}}, true
}

// percentLiterals is v with each random() left for a percentage, one of
// percentages alone, as the percentage it works out to, those in other
// functions too where nested: what a registered <percentage> keeps, and
// a colour.
func percentLiterals(v []Component, nested bool) []Component {
	if !hasRandom(v) {
		return v
	}
	out := make([]Component, len(v))
	copy(out, v)
	for i, c := range out {
		if c.Kind != Function {
			continue
		}
		if nested || isFn(c, fnRandom) {
			out[i].Args = percentLiterals(c.Args, nested)
		}
		if !isFn(c, fnRandom) {
			continue
		}
		d, err := parseRandom(splitOn(out[i].Args, func(c Component) bool { return c.Kind == Comma }))
		if p, only := percentOnly(d); err == nil && only && !math.IsNaN(p) && !math.IsInf(p, 0) {
			out[i] = Component{Token: Token{Kind: Percentage, Num: p, Text: strconv.FormatFloat(p, 'g', -1, 64) + "%"}}
		}
	}
	return out
}

// percentRandom reports whether v holds a random() left for a
// percentage.
func percentRandom(v []Component) bool {
	for _, c := range v {
		if c.Kind != Function {
			continue
		}
		if parts := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma }); isFn(c, fnRandom) && len(parts) > 1 {
			for _, p := range parts[1:] {
				if d, err := parseCalc(p); err == nil && d.HasPercent() {
					return true
				}
			}
		}
		if percentRandom(c.Args) {
			return true
		}
	}
	return false
}

// randomComputedText writes v, a value holding a random() left for a
// percentage, as Chrome's computed value: random(fixed n, ...), n its
// key's number and its arguments computed, in the rest of the value.
func (x *readBack) randomComputedText(v []Component) string {
	var b strings.Builder
	for i, c := range items(v) {
		if i > 0 && c.Kind != Comma {
			b.WriteByte(' ')
		}
		switch {
		case c.Kind == Comma:
			b.WriteByte(',')
		case c.Kind == Function && isFn(c, fnRandom):
			b.WriteString(x.randomText(c))
		case c.Kind == Function:
			b.WriteString(strings.ToLower(c.Text) + "(" + x.randomComputedText(c.Args) + ")")
		case c.Kind == Dimension:
			b.WriteString(x.written([]Component{c}))
		default:
			b.WriteString(c.String())
		}
	}
	return b.String()
}

// randomText writes random() c, keyed fixed, as Chrome's computed value.
func (x *readBack) randomText(c Component) string {
	parts := splitOn(c.Args, func(c Component) bool { return c.Kind == Comma })
	out := make([]string, 0, len(parts))
	for i, p := range parts {
		if i == 0 {
			n := 0.0
			if key := trim(p); len(key) > 1 {
				if d, err := parseCalc(key[1:]); err == nil {
					n, _ = d.Constant()
				}
			}
			out = append(out, kwFixed+" "+decimal(float32(min(max(n, 0), 1))))
			continue
		}
		d, err := parseCalc(p)
		if err != nil {
			out = append(out, asWritten(trim(p)))
			continue
		}
		out = append(out, argText(d.Absolute(x.Units(&d)), "px"))
	}
	return "random(" + strings.Join(out, ", ") + ")"
}
