package css

import (
	"strconv"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// A late value is one only an element can settle (decision 0299, phase 5): a
// declaration read through var(), env(), attr() or the sibling functions
// keeps, beside its tokens, a style.Late of the property's own type, made
// once at parse. The engine calls it on each element and handles no token
// for it: what comes back is a specified value it places, a keyword of the
// cascade, or false, the property then unset. Today a width read through
// variables, the environment, the element's attributes and its place among
// its siblings is late this way; the other late functions stay on the token
// path, and so does an attr() typed by a syntax, type(<…>), whose check
// reads the scheme and the medium through the context.

// settlesLate reports whether the late functions of v, at any depth, are
// those a late value replaces: var(), env(), an attr() without type(),
// sibling-index() and sibling-count().
func settlesLate(v []Component) bool {
	for _, c := range v {
		if c.Kind == Function && substitutes(c) && !replacesLate(c) && !isFn(c, fnRandom) {
			return false
		}
		if !settlesLate(c.Args) {
			return false
		}
	}

	return true
}

// replacesLate reports whether a late value replaces function c itself.
func replacesLate(c Component) bool {
	switch {
	case isFn(c, "var"), isFn(c, "env"):
		return true
	case isFn(c, "attr"):
		_, kind, _, _ := attrArgs(c)
		return kind.Kind != Function || !isFn(kind, "type")
	case isFn(c, fnSiblingIndex), isFn(c, fnSiblingCount):
		return len(trim(c.Args)) == 0
	default:
		return false
	}
}

// lateOf is the late value of the described longhand name whose value v is
// read through variables and the environment: on an element, the var() and
// env() of v are replaced by what the element answers, the result is held to
// the property's grammar as a substituted value is, then read with the
// property's own read. A random() a variable brings in is keyed to written, the
// property's name in the declaration, as one written there is at parse; one that
// read keeps no maths for is read as the number it draws.
func lateOf[Specified any](
	name, written string,
	v []Component,
	read func([]Component) (Specified, bool),
) *style.Late[Specified] {
	grammar := checks[name]
	settle := func(el style.Element) (style.Value[Specified], bool) {
		var none style.Value[Specified]
		substituted, ok := replaceVariables(el, v)
		if !ok {
			return none, false
		}
		substituted = items(substituted)
		if len(substituted) == 0 {
			return none, false
		}
		if keyword := globalKeyword(substituted); keyword != "" {
			return style.Value[Specified]{Keyword: rules.KeywordNamed(keyword)}, true
		}
		if urlTainted(substituted, false) {
			return none, false
		}
		if hasRandom(substituted) && !onlyRandom(v) {
			substituted = keyRandoms(substituted, written)
		}
		substituted = keyedRandoms(name, substituted, drawsFor(el))
		specified, ok := readBy(grammar, read, substituted)
		if !ok && hasRandom(substituted) {
			specified, ok = readBy(grammar, read, literalRandoms(substituted))
		}

		return style.Value[Specified]{Specified: specified}, ok
	}

	return &style.Late[Specified]{For: settle}
}

// readBy is what read gives of v, false where grammar refuses it.
func readBy[Specified any](
	grammar func([]Component) error,
	read func([]Component) (Specified, bool),
	v []Component,
) (Specified, bool) {
	if grammar != nil && grammar(v) != nil {
		var none Specified
		return none, false
	}

	return read(v)
}

// replaceVariables is v with each var(), env(), attr() and sibling function
// replaced by what it stands for on el, at any depth; false where one stands
// for nothing. A value that is one such function is what it stands for,
// nothing copied.
func replaceVariables(el style.Element, v []Component) ([]Component, bool) {
	if !hasVar(v) {
		return v, true
	}
	if whole, alone := soleWord(v); alone && whole.Kind == Function && replacesLate(whole) {
		return replacedValue(el, whole)
	}
	out := make([]Component, 0, len(v))
	for _, c := range v {
		switch {
		case c.Kind == Function && replacesLate(c):
			value, ok := replacedValue(el, c)
			if !ok {
				return nil, false
			}
			out = append(out, value...)
		case len(c.Args) > 0:
			args, ok := replaceVariables(el, c.Args)
			if !ok {
				return nil, false
			}
			c.Args = args
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}

	return out, true
}

// replacedValue is what var(), env(), attr() or a sibling function c stands
// for on el: the custom property, the environment variable or the attribute
// it names, or the element's place; a custom property tainted whole when
// any part of it is, the sibling functions it holds answered too
// (replaceSiblings);
// else the fallback with its own functions replaced; false when it has
// neither.
func replacedValue(el style.Element, c Component) ([]Component, bool) {
	switch {
	case isFn(c, "attr"):
		return attributeValue(el, c)
	case isFn(c, fnSiblingIndex), isFn(c, fnSiblingCount):
		return siblingValue(el, c), true
	}
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return nil, false
	}
	name := args[0].Text
	rest := trim(args[1:])
	if isFn(c, "env") && len(rest) > 0 && rest[0].Kind != Comma {
		// envValue refuses it before it looks the name up
		return nil, false
	}
	var kept answer
	switch {
	case isFn(c, "var") && strings.HasPrefix(name, "--"):
		kept = customOf(el, name)
	case isFn(c, "env"):
		kept = environmentOf(el, name)
	default:
		return nil, false
	}
	if kept.has {
		if !kept.ours {
			return nil, false
		}
		if isFn(c, "var") && readsElement(kept.value) {
			return replaceSiblings(el, taintedWhole(kept.value)), true
		}

		return taintedWhole(kept.value), true
	}
	if len(rest) == 0 || rest[0].Kind != Comma {
		return nil, false
	}

	return replaceVariables(el, trim(rest[1:]))
}

// customReader is an element that gives a custom property as the language's own
// type: Custom answers the same behind an interface, which allocates each time.
type customReader interface {
	customValue(name string) ([]Component, bool)
}

// answer is what an element answers for a name: whether it has one, and its
// value where it is kept as this language keeps one (ours).
type answer struct {
	value []Component
	has   bool
	ours  bool
}

// customOf is el's answer for the custom property name.
func customOf(el style.Element, name string) answer {
	if own, reads := el.(customReader); reads {
		value, has := own.customValue(name)
		return answer{value: value, has: has, ours: true}
	}

	kept, has := el.Custom(name)
	value, ours := kept.([]Component)

	return answer{value: value, has: has, ours: ours}
}

// environmentOf is el's answer for the environment variable name.
func environmentOf(el style.Element, name string) answer {
	kept, has := el.Environment(name)
	value, ours := kept.([]Component)

	return answer{value: value, has: has, ours: ours}
}

// attrArgs are the parts of attr() c: the attribute's name, the kind its
// value is read as (none for a string), its fallback and whether it has
// one; ok false where the arguments are not attr()'s.
func attrArgs(c Component) (string, Component, []Component, bool) {
	args := trim(c.Args)
	if len(args) == 0 || args[0].Kind != Ident {
		return "", Component{}, nil, false
	}
	name := args[0].Text
	var kind Component
	rest := trim(args[1:])
	if len(rest) > 0 && rest[0].Kind != Comma {
		kind, rest = rest[0], trim(rest[1:])
	}
	if len(rest) == 0 {
		return name, kind, nil, true
	}
	if rest[0].Kind != Comma {
		return "", Component{}, nil, false
	}

	return name, kind, trim(rest[1:]), true
}

// attributeValue is what attr() c stands for on el, as attrValue reads it on
// the token path: the attribute as a string without a kind or as
// raw-string, else as a number in the unit, the percentage or the plain
// number the kind names; else the fallback, with its own functions
// replaced; else the empty string where a string was asked. What an
// attribute gives is tainted, so no address is built from it.
func attributeValue(el style.Element, c Component) ([]Component, bool) {
	name, kind, fallback, ok := attrArgs(c)
	if !ok {
		return nil, false
	}
	asString := kind.Kind == EOF || isWord(kind, "raw-string")
	if text, set := el.Attribute(name); set {
		if asString {
			return tainted([]Component{{Token: Token{Kind: String, Text: text}}}), true
		}
		if value, read := attributeIn(text, kind); read {
			return tainted(value), true
		}
	}
	if fallback != nil {
		replaced, replacedOK := replaceVariables(el, fallback)
		return tainted(replaced), replacedOK
	}
	if asString {
		return tainted([]Component{{Token: Token{Kind: String}}}), true
	}

	return nil, false
}

// attributeIn is the attribute text text read as the number kind names:
// a percentage with %, a plain number with number, else a dimension in
// the unit kind is.
func attributeIn(text string, kind Component) ([]Component, bool) {
	var unit string
	switch {
	case kind.Kind == Ident:
		unit = kind.Text
	case kind.Kind == Delim && kind.Text == "%":
		unit = "%"
	default:
		return nil, false
	}
	v := trim(componentsOf(text))
	if len(v) != 1 || v[0].Kind != Number {
		return nil, false
	}
	n := v[0]
	switch unit {
	case "%":
		n.Kind = Percentage
		return []Component{n}, true
	case kwNumber:
		return []Component{n}, true
	}
	if _, err := dimOf(Component{Token: Token{Kind: Dimension, Num: 1, Unit: unit}}); err != nil {
		return nil, false
	}
	n.Kind, n.Unit = Dimension, unit

	return []Component{n}, true
}

// replaceSiblings is v, a custom property's value that reads the element,
// with each bare sibling function replaced by what it stands for on el, at
// any depth; nothing else of it is replaced, as the token path works out the
// element maths of a substituted value alone (elementMath).
func replaceSiblings(el style.Element, v []Component) []Component {
	out := make([]Component, 0, len(v))
	for _, c := range v {
		switch {
		case c.Kind == Function && (isFn(c, fnSiblingIndex) || isFn(c, fnSiblingCount)) && len(trim(c.Args)) == 0:
			out = append(out, siblingValue(el, c)...)
		case len(c.Args) > 0:
			c.Args = replaceSiblings(el, c.Args)
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}

	return out
}

// siblingValue is the number sibling-index() or sibling-count() c stands
// for on el, tainted as c is.
func siblingValue(el style.Element, c Component) []Component {
	index, count := el.SiblingPlace()
	n := index
	if isFn(c, fnSiblingCount) {
		n = count
	}
	number := Component{Token: Token{Kind: Number, Num: float64(n), Int: true}}
	number.Tainted = c.Tainted

	return []Component{number}
}

// lateAsks is what the element noted of the questions a late value asked
// while it was settled: unshared when an answer was not the custom
// properties' (the environment, an attribute, the place among the
// siblings), so the value is kept for no other element.
type lateAsks struct {
	unshared bool
}

// Custom is style.Element's: the custom property name on the element, as the
// language keeps it ([]Component behind the interface), false where it is not
// set or in a cycle. In the model the custom properties are the one question
// a late value asks, and the map that holds them is the record of it: a
// settled value is shared by the elements whose map it is (settled), and a
// property set later gives the element another map. A value that holds
// random() is read as any other: its key is kept in the maths, and the
// element gives the number where the value is resolved (RandomNumber).
func (x *ctx) Custom(name string) (any, bool) {
	value, ok := x.customValue(name)
	if !ok {
		return nil, false
	}

	return value, true
}

// customValue is customReader's: what Custom answers, in its own type.
func (x *ctx) customValue(name string) ([]Component, bool) {
	return x.reader().lookup(name)
}

// Environment is style.Element's: the environment variable name, as the
// language keeps it, false where the environment defines no such name. Its
// answer is the document's, not the custom properties': noted (lateAsks),
// so the settled value is kept for no other element, as a substituted one
// that read the environment was not.
func (x *ctx) Environment(name string) (any, bool) {
	x.late.unshared = true
	pixels, ok := x.env.variable(name)
	if !ok {
		return nil, false
	}
	text := strconv.FormatFloat(float64(pixels), 'f', -1, 32) + "px"

	return parsedVar(text), true
}

// Attribute is style.Element's: the element's attribute name as written,
// else its lowercase one (attributeNamed), false where it has neither. The answer is the element's own: noted as
// unshared (lateAsks), and the whole style as the element's (perNode), so
// the style cache holds it for no other element, as attrValue did.
func (x *ctx) Attribute(name string) (string, bool) {
	if x.node == nil {
		return "", false
	}
	x.perNode = true
	x.late.unshared = true

	return attributeNamed(x.node, name)
}

// SiblingPlace is style.Element's: the element's place among its parent's
// elements, from 1, and how many they are (siblings). The answer is the
// element's own: noted as unshared (lateAsks) and the whole style as the
// element's (perNode), as rewriteMath noted it.
func (x *ctx) SiblingPlace() (int, int) {
	x.perNode = true
	x.late.unshared = true

	return siblings(x.node)
}

// settled is d's late value settled on the element by settle, and whether it is
// kept for the elements whose custom properties are the same map, as the
// substituted values are (subCache). It is the element's own when the cache is
// off, or when an answer was not the custom properties' (lateAsks.unshared).
func (x *ctx) settled(
	settle func(x *ctx, late any) (any, rules.Keyword, bool),
	d *Declaration,
	late any,
) (lateEntry, bool) {
	key, keyed := x.subKeyOf(d)
	if keyed {
		if kept, found := x.varsCache.subs.findSettled(key); found {
			return kept, true
		}
	}

	x.late = lateAsks{}
	specified, keyword, ok := settle(x, late)
	shared := keyed && !x.late.unshared
	x.late = lateAsks{}

	settled := lateEntry{specified: specified, keyword: keyword, ok: ok}
	if shared {
		x.varsCache.subs.storeSettled(key, settled)
	}

	return settled, shared
}
